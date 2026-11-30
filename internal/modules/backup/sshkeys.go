package backup

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"
)

// generateKey erzeugt ein ed25519-Schlüsselpaar: privat im OpenSSH-Format, öffentlich als
// Zeile für authorized_keys (mit Kommentar), dazu der Fingerabdruck (SHA256).
func generateKey(comment string) (private, public, fingerprint string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", "", err
	}
	block, err := ssh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return "", "", "", err
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", "", err
	}
	return string(pem.EncodeToMemory(block)), authorizedLine(sshPub, comment), ssh.FingerprintSHA256(sshPub), nil
}

var errKeyEncrypted = apiError{status: 400, code: "key_encrypted"}

// importKey liest einen vorhandenen privaten Schlüssel (OpenSSH, PEM). Schlüssel mit Kennwort
// werden abgelehnt: Borg läuft ohne Rückfrage.
func importKey(privatePEM, comment string) (private, public, fingerprint string, err error) {
	privatePEM = strings.TrimSpace(strings.ReplaceAll(privatePEM, "\r\n", "\n"))
	if privatePEM == "" || len(privatePEM) > 64<<10 {
		return "", "", "", badRequest("invalid_key")
	}
	signer, err := ssh.ParsePrivateKey([]byte(privatePEM))
	if err != nil {
		var missing *ssh.PassphraseMissingError
		if errors.As(err, &missing) {
			return "", "", "", errKeyEncrypted
		}
		return "", "", "", badRequest("invalid_key")
	}
	return privatePEM + "\n", authorizedLine(signer.PublicKey(), comment), ssh.FingerprintSHA256(signer.PublicKey()), nil
}

func authorizedLine(pub ssh.PublicKey, comment string) string {
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))
	comment = strings.Map(func(r rune) rune {
		if r <= ' ' || r == 0x7f {
			return '-'
		}
		return r
	}, comment)
	if comment != "" {
		line += " " + comment
	}
	return line
}

// hostFingerprint liest den ersten Host-Schlüssel aus einer known_hosts-Datei und gibt seinen
// Fingerabdruck zurück; "" wenn die Datei fehlt oder leer ist.
func hostFingerprint(file string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		_, _, key, _, _, err := ssh.ParseKnownHosts(sc.Bytes())
		if err == nil && key != nil {
			return ssh.FingerprintSHA256(key)
		}
	}
	return ""
}
