package push

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/hkdf"
)

// Verschlüsselung und Anmeldung für Web-Push ohne fremde Bibliothek, nur mit der
// Standardbibliothek und golang.org/x/crypto (das FerrumCloud ohnehin für Argon2 nutzt):
//   - RFC 8291 (Message Encryption for Web Push) mit dem Inhaltsformat aes128gcm aus RFC 8188,
//   - RFC 8292 (VAPID): ein JWT mit ES256, das der Push-Dienst gegen den öffentlichen
//     Schlüssel prüft, den der Browser beim Abonnieren bekommen hat.

var b64 = base64.RawURLEncoding

// decodeB64 nimmt base64url mit und ohne Auffüllung an, wie es Browser unterschiedlich liefern.
func decodeB64(s string) ([]byte, error) {
	return b64.DecodeString(strings.TrimRight(s, "="))
}

// recordSize ist die Größe eines Datensatzes nach RFC 8188. Push-Nachrichten passen immer in
// einen einzigen; 4096 ist der übliche Wert.
const recordSize = 4096

// maxPlaintext: Push-Dienste nehmen höchstens 4096 Byte Körper an; abzüglich Kopf (86 Byte),
// Begrenzer und Prüfsumme bleibt etwas mehr als 3990 Byte für die Nachricht.
const maxPlaintext = 3900

var errTooLarge = errors.New("push payload too large")

// encrypt verschlüsselt eine Nachricht für ein Abo nach RFC 8291. uaPublic ist der öffentliche
// Schlüssel des Browsers (p256dh, 65 Byte unkomprimiert), authSecret dessen Geheimnis (auth, 16
// Byte). salt und asPrivate sind nur für Tests vorgebbar; im Betrieb sind sie bei jeder Nachricht
// neu und zufällig.
func encrypt(plaintext, uaPublic, authSecret, salt []byte, asPrivate *ecdh.PrivateKey) ([]byte, error) {
	if len(plaintext) > maxPlaintext {
		return nil, errTooLarge
	}
	curve := ecdh.P256()
	ua, err := curve.NewPublicKey(uaPublic)
	if err != nil {
		return nil, errors.New("invalid p256dh key")
	}
	if len(authSecret) != 16 {
		return nil, errors.New("invalid auth secret")
	}
	if asPrivate == nil {
		if asPrivate, err = curve.GenerateKey(rand.Reader); err != nil {
			return nil, err
		}
	}
	if salt == nil {
		salt = make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return nil, err
		}
	}
	asPublic := asPrivate.PublicKey().Bytes()
	shared, err := asPrivate.ECDH(ua)
	if err != nil {
		return nil, err
	}

	// Schritt 1: Geheimnis aus ECDH und auth (RFC 8291, Abschnitt 3.4).
	keyInfo := append([]byte("WebPush: info\x00"), uaPublic...)
	keyInfo = append(keyInfo, asPublic...)
	ikm := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.New(sha256.New, shared, authSecret, keyInfo), ikm); err != nil {
		return nil, err
	}
	// Schritt 2: Inhaltsschlüssel und Nonce nach RFC 8188 aus salt.
	cek := make([]byte, 16)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: aes128gcm\x00")), cek); err != nil {
		return nil, err
	}
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: nonce\x00")), nonce); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	// Ein einziger, letzter Datensatz: Nachricht und Begrenzer 0x02, ohne Auffüllung.
	record := append(append([]byte{}, plaintext...), 0x02)
	sealed := gcm.Seal(nil, nonce, record, nil)

	// Kopf nach RFC 8188: salt, Datensatzgröße, Länge und Kennung (der öffentliche Schlüssel des
	// Absenders, den der Browser für ECDH braucht).
	header := make([]byte, 0, 16+4+1+len(asPublic))
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(asPublic)))
	header = append(header, asPublic...)
	return append(header, sealed...), nil
}

// vapidKeys ist das Schlüsselpaar der Installation für VAPID.
type vapidKeys struct {
	private *ecdsa.PrivateKey
	public  []byte // 65 Byte unkomprimiert, so wie der Browser ihn als applicationServerKey will
}

func newVapidKeys() (*vapidKeys, error) {
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return vapidFromPrivate(k.Bytes())
}

// vapidFromPrivate baut das Schlüsselpaar aus den 32 Byte des privaten Schlüssels.
func vapidFromPrivate(raw []byte) (*vapidKeys, error) {
	priv, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, errors.New("invalid VAPID private key")
	}
	pub, err := priv.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	return &vapidKeys{private: priv, public: pub}, nil
}

// privateBytes gibt die 32 Byte des privaten Schlüssels zum Speichern zurück.
func (k *vapidKeys) privateBytes() ([]byte, error) {
	return k.private.Bytes()
}

// authorization baut die Kopfzeile Authorization nach RFC 8292 für einen Push-Dienst. aud ist der
// Ursprung des Endpunkts (Schema und Host), sub eine Kontaktadresse (https-Adresse oder mailto).
func (k *vapidKeys) authorization(endpoint, sub string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", errors.New("push endpoint must be an https url")
	}
	header, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	claims, _ := json.Marshal(map[string]any{
		"aud": u.Scheme + "://" + u.Host,
		"exp": now.Add(12 * time.Hour).Unix(),
		"sub": sub,
	})
	signing := b64.EncodeToString(header) + "." + b64.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, k.private, digest[:])
	if err != nil {
		return "", err
	}
	// ES256: r und s je 32 Byte, aneinandergehängt.
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	jwt := signing + "." + b64.EncodeToString(sig)
	return "vapid t=" + jwt + ", k=" + b64.EncodeToString(k.public), nil
}
