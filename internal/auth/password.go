// Package auth enthält Kennwörter, den zweiten Faktor (TOTP), Sitzungen, Konten und die
// Sperre nach Fehlversuchen.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/crypto/argon2"
)

// Argon2id mit den Werten, die RFC 9106 als zweite Empfehlung für Systeme mit wenig Speicher
// nennt. 64 MiB je Anmeldung verkraftet auch ein kleiner NAS; die Werte stehen im gespeicherten
// Hash, spätere Anhebungen lassen alte Hashes also gültig.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 2
	argonKeyLen  = 32
	argonSaltLen = 16
)

// MinPasswordLength ist die kleinste zulässige Kennwortlänge in Zeichen.
const MinPasswordLength = 8

var errBadHash = errors.New("malformed password hash")

// Jede Argon2-Rechnung belegt 64 MiB. Ohne Grenze könnte jemand ohne Konto mit vielen
// gleichzeitigen Anmeldeversuchen den Speicher des Servers aufbrauchen; mehr als vier laufen
// deshalb nie gleichzeitig, weitere warten.
const maxParallelArgon = 4

var (
	argonSem    = make(chan struct{}, maxParallelArgon)
	argonActive atomic.Int32 // für Tests: gerade laufende Rechnungen
	argonPeak   atomic.Int32 // für Tests: höchster Stand
)

// argonKey rechnet Argon2id unter der Grenze für gleichzeitige Rechnungen.
func argonKey(password, salt []byte, time, memory uint32, threads uint8, keyLen uint32) []byte {
	argonSem <- struct{}{}
	defer func() { <-argonSem }()
	n := argonActive.Add(1)
	defer argonActive.Add(-1)
	for {
		peak := argonPeak.Load()
		if n <= peak || argonPeak.CompareAndSwap(peak, n) {
			break
		}
	}
	return argon2.IDKey(password, salt, time, memory, threads, keyLen)
}

// HashPassword gibt das Kennwort als Argon2id-Hash im üblichen PHC-Format zurück.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argonKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword prüft das Kennwort gegen einen Hash aus HashPassword. Ein unlesbarer Hash
// gilt als falsches Kennwort.
func VerifyPassword(password, encoded string) bool {
	ok, err := verifyPassword(password, encoded)
	return err == nil && ok
}

func verifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errBadHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errBadHash
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, errBadHash
	}
	if memory == 0 || time == 0 || threads == 0 || memory > 1024*1024 {
		return false, errBadHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errBadHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, errBadHash
	}
	got := argonKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// DummyVerify kostet so viel Zeit wie eine echte Prüfung. Für unbekannte Benutzernamen, damit
// die Antwortzeit nicht verrät, ob es ein Konto gibt.
func DummyVerify(password string) {
	dummyOnce.Do(func() {
		dummyHash, _ = HashPassword("ferrumnix-dummy-password")
	})
	VerifyPassword(password, dummyHash)
}
