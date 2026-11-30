package files

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Versand über SMTP für den Mail-Client (Etappe 2). Wie beim IMAP-Zugang bleibt das Kennwort in
// diesem Paket: der Mail-Client übergibt die fertige Nachricht, Absender und Empfänger.
//
// Regeln: nur verschlüsselt (implizites TLS auf 465 oder STARTTLS, das dann Pflicht ist, sonst
// Abbruch vor der Anmeldung), Zertifikat geprüft, Anmeldung PLAIN oder LOGIN erst nach TLS,
// Zieladresse nach der Namensauflösung geprüft (smtpAddrAllowed: im Heimnetz nur die SMTP-Ports,
// für Administratoren jeder Port), feste Fristen.

const (
	smtpConnectTimeout = 30 * time.Second
	smtpSendTimeout    = 3 * time.Minute // ganze Sitzung samt DATA
)

// ErrNoSMTP heißt: das Postfach hat keinen SMTP-Server eingetragen.
var ErrNoSMTP = errors.New("smtp not configured")

// errSMTPNoTLS: der Server bietet bei STARTTLS keine Verschlüsselung an.
var errSMTPNoTLS = errors.New("server offers no STARTTLS")

// smtpConn sind die Angaben für eine SMTP-Sitzung.
type smtpConn struct {
	host, tls, username, password string
	port                          int
	admin                         bool
}

// smtpConnOf baut die Angaben aus einem Postfach: Benutzer und Kennwort des SMTP-Zugangs, wenn
// eingetragen, sonst die des IMAP-Zugangs.
func (m *Module) smtpConnOf(mb Mailbox, admin bool) (smtpConn, error) {
	if mb.SMTPHost == "" {
		return smtpConn{}, ErrNoSMTP
	}
	if m.secrets == nil {
		return smtpConn{}, errNoSecrets
	}
	var password string
	var err error
	if mb.smtpPassword != "" {
		password, err = m.secrets.Open(mailSMTPPasswordPurpose, mb.smtpPassword)
	} else {
		password, err = m.mailPassword(mb)
	}
	if err != nil {
		return smtpConn{}, err
	}
	user := mb.SMTPUsername
	if user == "" {
		user = mb.Username
	}
	return smtpConn{host: mb.SMTPHost, port: mb.SMTPPort, tls: mb.SMTPTLS, username: user, password: password, admin: admin}, nil
}

// smtpSession öffnet eine verschlüsselte, angemeldete SMTP-Sitzung.
func (m *Module) smtpSession(ctx context.Context, c smtpConn) (*smtp.Client, net.Conn, error) {
	allowed := m.smtpAllowed
	if allowed == nil {
		allowed = smtpAddrAllowed
	}
	addr := net.JoinHostPort(c.host, strconv.Itoa(c.port))
	d := net.Dialer{Timeout: smtpConnectTimeout, Control: func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		if !allowed(net.ParseIP(host), c.port, c.admin) {
			return errMailNotAllowed
		}
		return nil
	}}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, &mailDialError{err}
	}
	deadline := time.Now().Add(smtpSendTimeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	raw.SetDeadline(deadline)
	cfg := &tls.Config{ServerName: c.host, MinVersion: tls.VersionTLS12}
	if m.smtpTLS != nil {
		cfg = m.smtpTLS.Clone()
		cfg.ServerName = c.host
	}
	var conn net.Conn = raw
	if c.tls == "tls" {
		tc := tls.Client(raw, cfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, nil, err
		}
		conn = tc
	}
	client, err := smtp.NewClient(conn, c.host)
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	if err := client.Hello(helloName(c.host)); err != nil {
		client.Close()
		return nil, nil, err
	}
	if c.tls != "tls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			client.Close()
			return nil, nil, errSMTPNoTLS
		}
		if err := client.StartTLS(cfg); err != nil {
			client.Close()
			return nil, nil, err
		}
	}
	if c.username != "" {
		ok, mechs := client.Extension("AUTH")
		if !ok {
			client.Close()
			return nil, nil, errors.New("server offers no authentication")
		}
		var a smtp.Auth
		upper := " " + strings.ToUpper(mechs) + " "
		switch {
		case strings.Contains(upper, " PLAIN "):
			a = smtp.PlainAuth("", c.username, c.password, c.host)
		case strings.Contains(upper, " LOGIN "):
			a = &loginAuth{username: c.username, password: c.password}
		default:
			client.Close()
			return nil, nil, errors.New("no supported authentication method")
		}
		if err := client.Auth(a); err != nil {
			client.Close()
			return nil, nil, fmt.Errorf("authentication failed: %w", err)
		}
	}
	return client, conn, nil
}

// helloName ist der Name im EHLO. Ohne eigenen Rechnernamen nehmen manche Server "localhost"
// übel; ein Platzhalter mit Domain genügt allen gängigen Submission-Servern.
func helloName(string) string { return "ferrumcloud.localdomain" }

// sendSMTP sendet eine fertige Nachricht.
func (m *Module) sendSMTP(ctx context.Context, c smtpConn, from string, rcpts []string, msg []byte) error {
	client, conn, err := m.smtpSession(ctx, c)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer client.Close()
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, r := range rcpts {
		if err := client.Rcpt(r); err != nil {
			return fmt.Errorf("recipient %s: %w", r, err)
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// loginAuth ist das ältere Verfahren LOGIN (Benutzer und Kennwort einzeln abgefragt), das manche
// Server statt PLAIN anbieten. Nur über TLS.
type loginAuth struct{ username, password string }

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("unencrypted connection")
	}
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(fromServer))) {
	case "username:", "user name", "username":
		return []byte(a.username), nil
	case "password:", "password":
		return []byte(a.password), nil
	}
	return nil, errors.New("unexpected server challenge")
}

// SendMail sendet eine fertige Nachricht über den SMTP-Zugang eines eigenen Postfachs mit
// eingeschaltetem Client. from ist die Adresse für MAIL FROM, rcpts alle Empfänger (auch Bcc).
func (m *Module) SendMail(ctx context.Context, userID, id int64, admin bool, from string, rcpts []string, msg []byte) error {
	mb, err := m.ownMailbox(ctx, userID, id)
	if err != nil || !mb.ClientEnabled {
		return errNotFound
	}
	c, err := m.smtpConnOf(mb, admin)
	if err != nil {
		return err
	}
	return m.sendSMTP(ctx, c, from, rcpts, msg)
}

// TestSMTP meldet sich am SMTP-Server eines eigenen Postfachs an und wieder ab.
func (m *Module) TestSMTP(ctx context.Context, userID, id int64, admin bool) error {
	mb, err := m.ownMailbox(ctx, userID, id)
	if err != nil || !mb.ClientEnabled {
		return errNotFound
	}
	c, err := m.smtpConnOf(mb, admin)
	if err != nil {
		return err
	}
	client, conn, err := m.smtpSession(ctx, c)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer client.Close()
	return client.Quit()
}
