package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/config"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

// recoverCommand ist der Notfallweg, wenn ein Konto nicht mehr hineinkommt (Kennwort vergessen,
// Handy mit der Authenticator-App verloren). Er läuft auf dem Server selbst, also nur für jemanden,
// der dort ohnehin an die Daten kommt:
//
//	ferrumcloud reset-access <benutzer> [-data <ordner>]
//
// Das Konto bekommt ein neues, zufälliges Kennwort, der zweite Faktor wird zurückgesetzt (ein
// Administrator richtet ihn bei der nächsten Anmeldung neu ein) und alle Sitzungen enden.
const recoverCommand = "reset-access"

func runRecover(args []string, getenv func(string) string, out io.Writer) error {
	if len(args) == 0 || args[0] == "" || args[0][0] == '-' {
		return errors.New("usage: ferrumcloud reset-access <username> [-data <dir>]")
	}
	username := args[0]
	cfg, err := config.Load(args[1:], getenv)
	if err != nil {
		return err
	}
	dbPath := filepath.Join(cfg.DataDir, "ferrumnix.db")
	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("no FerrumCloud database at %s", dbPath)
	}
	db, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx := context.Background()
	users := auth.NewUsers(db)
	u, err := users.ByName(ctx, username)
	if err != nil {
		return fmt.Errorf("no account named %q", username)
	}
	password, err := randomPassword(20)
	if err != nil {
		return err
	}
	if err := users.SetPassword(ctx, u.ID, password); err != nil {
		return err
	}
	if err := users.ResetTOTP(ctx, u.ID); err != nil {
		return err
	}
	// App-Kennwörter (CardDAV, CalDAV) ebenfalls widerrufen: wer den Notfallzugang braucht,
	// weiß nicht, wer sonst noch Zugang hat.
	if err := auth.NewAppPasswords(db).RevokeAll(ctx, u.ID); err != nil {
		return err
	}
	fmt.Fprintf(out, "Account %q has a new password:\n\n    %s\n\n", u.Username, password)
	fmt.Fprintln(out, "The second factor was reset, all sessions were ended and all app passwords were revoked.")
	if u.IsAdmin {
		fmt.Fprintln(out, "Set up the authenticator app again right after signing in.")
	}
	// Der Passwort-Tresor hängt am alten Kennwort; mit dem neuen öffnet er sich nicht mehr.
	var vaults int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM vault_keys WHERE user_id = ?", u.ID).Scan(&vaults); err == nil && vaults > 0 {
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "WARNING: this account has a password vault. It no longer opens with the new password,")
		fmt.Fprintln(out, "only with its recovery key. Without the recovery key the stored passwords are lost.")
	}
	return nil
}

// randomPassword erzeugt ein Kennwort aus gut unterscheidbaren Zeichen (ohne 0/O und 1/l/I),
// damit es sich vom Bildschirm abtippen lässt.
func randomPassword(n int) (string, error) {
	const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	for i := range b {
		k, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[k.Int64()]
	}
	return string(b), nil
}
