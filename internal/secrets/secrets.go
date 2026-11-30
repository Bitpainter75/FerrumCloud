// Package secrets verschlüsselt Geheimnisse, die FerrumCloud speichern muss (etwa Kennwörter von
// Postfächern), mit AES-256-GCM. Der Schlüssel liegt nie in der Datenbank: er kommt aus der
// Umgebungsvariable FERRUMCLOUD_SECRET_KEY (Base64, 32 Byte) oder aus der Datei secret.key im
// Datenverzeichnis, die beim ersten Start angelegt wird. Wer die Datenbank (oder einen
// Schnappschuss davon) hat, aber nicht den Schlüssel, kann die Geheimnisse nicht lesen. Geht der
// Schlüssel verloren, sind sie verloren: secret.key muss deshalb mitgesichert werden.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// EnvKey ist die Umgebungsvariable mit dem Schlüssel; sie geht vor der Datei.
const EnvKey = "FERRUMCLOUD_SECRET_KEY"

// KeyFile ist der Name der Schlüsseldatei im Datenverzeichnis.
const KeyFile = "secret.key"

// version kennzeichnet das Verfahren im gespeicherten Wert, damit es sich später ändern lässt,
// ohne alte Werte unlesbar zu machen.
const version = "v1:"

var (
	ErrBadKey   = errors.New("secret key must be 32 bytes, base64 encoded")
	ErrBadValue = errors.New("sealed value is damaged or was sealed with another key")
)

// Box ver- und entschlüsselt mit einem Schlüssel.
type Box struct {
	aead   cipher.AEAD
	macKey []byte
}

// New baut eine Box aus einem Schlüssel von 32 Byte.
func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		return nil, ErrBadKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	// Eigener Schlüssel für MAC, abgeleitet aus dem Hauptschlüssel, damit derselbe Schlüssel nie
	// für zwei Verfahren dient.
	h := hmac.New(sha256.New, key)
	h.Write([]byte("ferrumnix mac key v1"))
	return &Box{aead: aead, macKey: h.Sum(nil)}, nil
}

// Load holt den Schlüssel aus der Umgebung oder aus dataDir/secret.key und legt die Datei an,
// wenn es sie noch nicht gibt (nur für den Besitzer lesbar).
func Load(dataDir string, getenv func(string) string) (*Box, error) {
	if v := strings.TrimSpace(getenv(EnvKey)); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", EnvKey, ErrBadKey)
		}
		return New(key)
	}
	path := filepath.Join(dataDir, KeyFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			// Gleichzeitig von einem anderen Start angelegt: dessen Schlüssel gilt.
			return Load(dataDir, getenv)
		}
		if err != nil {
			return nil, err
		}
		_, err = f.WriteString(base64.StdEncoding.EncodeToString(key) + "\n")
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
			return nil, err
		}
		return New(key)
	}
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, ErrBadKey)
	}
	return New(key)
}

// Seal verschlüsselt plain. purpose bindet den Wert an seinen Zweck (etwa "mail.password"):
// ein Wert lässt sich nur mit demselben Zweck wieder öffnen, ein vertauschtes Feld fällt auf.
func (b *Box) Seal(purpose, plain string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := b.aead.Seal(nonce, nonce, []byte(plain), []byte(purpose))
	return version + base64.RawStdEncoding.EncodeToString(out), nil
}

// Open entschlüsselt einen Wert aus Seal mit demselben Zweck.
func (b *Box) Open(purpose, sealed string) (string, error) {
	if !strings.HasPrefix(sealed, version) {
		return "", ErrBadValue
	}
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(sealed, version))
	if err != nil || len(raw) < b.aead.NonceSize() {
		return "", ErrBadValue
	}
	n := b.aead.NonceSize()
	plain, err := b.aead.Open(nil, raw[:n], raw[n:], []byte(purpose))
	if err != nil {
		return "", ErrBadValue
	}
	return string(plain), nil
}

// MAC liefert einen HMAC-SHA256 über data, gebunden an purpose, als Hex. Für Werte, die nur
// verglichen und nie wieder gelesen werden müssen (etwa Wiederherstellungscodes): wer nur die
// Datenbank hat, kann sie ohne den Schlüssel auch nicht durch Durchprobieren finden.
func (b *Box) MAC(purpose, data string) string {
	h := hmac.New(sha256.New, b.macKey)
	h.Write([]byte(purpose))
	h.Write([]byte{0})
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
