package files

import (
	"context"

	"github.com/emersion/go-imap/v2/imapclient"
)

// Schnittstelle für den Mail-Client (Modul mail). Die Postfächer gehören weiter zum Modul files,
// weil der Mailabruf in den Eingang sie nutzt; der Mail-Client bekommt nur, was er braucht: die
// eigenen Postfächer mit eingeschaltetem Client, eine angemeldete IMAP-Verbindung und den Versand
// über SMTP (mail_smtp.go). Das Kennwort verlässt dieses Paket nie.

// MailAccount ist ein Postfach aus Sicht des Mail-Clients, ohne Zugangsdaten.
type MailAccount struct {
	ID       int64
	OwnerID  int64
	Name     string
	Address  string
	Username string
	Host     string
	// Schreiben (Etappe 2): Anzeigename im Absender, Signatur, und ob ein SMTP-Server
	// eingetragen ist.
	DisplayName   string
	SignatureText string
	SignatureHTML string
	CanSend       bool
}

func accountOf(mb Mailbox) MailAccount {
	return MailAccount{ID: mb.ID, OwnerID: mb.ownerID, Name: mb.Name, Address: mb.Address, Username: mb.Username,
		Host: mb.Host, DisplayName: mb.DisplayName, SignatureText: mb.SignatureText, SignatureHTML: mb.SignatureHTML,
		CanSend: mb.SMTPHost != ""}
}

// MailAccounts nennt die eigenen Postfächer des Kontos, die im Mail-Client erscheinen sollen.
func (m *Module) MailAccounts(ctx context.Context, userID int64) ([]MailAccount, error) {
	list, err := m.mailboxes(ctx, "owner_id = ? AND client_enabled = 1", userID)
	if err != nil {
		return nil, err
	}
	out := make([]MailAccount, len(list))
	for i, mb := range list {
		out[i] = accountOf(mb)
	}
	return out, nil
}

// MailAccount lädt ein eigenes Postfach mit eingeschaltetem Client; fremde und abgeschaltete
// ergeben errNotFound (404), auch für Administratoren.
func (m *Module) MailAccount(ctx context.Context, userID, id int64) (MailAccount, error) {
	mb, err := m.ownMailbox(ctx, userID, id)
	if err != nil || !mb.ClientEnabled {
		return MailAccount{}, errNotFound
	}
	return accountOf(mb), nil
}

// DialMailAccount öffnet eine angemeldete IMAP-Verbindung zu einem eigenen Postfach. admin
// entscheidet wie beim Mailabruf über erlaubte Ports im Heimnetz (mailAddrAllowed).
func (m *Module) DialMailAccount(ctx context.Context, userID, id int64, admin bool) (*imapclient.Client, error) {
	mb, err := m.ownMailbox(ctx, userID, id)
	if err != nil || !mb.ClientEnabled {
		return nil, errNotFound
	}
	password, err := m.mailPassword(mb)
	if err != nil {
		return nil, err
	}
	return m.dial(ctx, mailConn{host: mb.Host, port: mb.Port, tls: mb.TLS, username: mb.Username, password: password, admin: admin})
}

// MailErrorFor ist die Meldung für die Oberfläche: für andere als Administratoren ohne
// Einzelheiten zum Verbindungsaufbau (siehe mailErrorFor).
func MailErrorFor(err error, admin bool) string { return mailErrorFor(err, admin) }

// IsNotFound sagt, ob ein Fehler aus diesem Paket "nicht gefunden" bedeutet.
func IsNotFound(err error) bool { return err == errNotFound }
