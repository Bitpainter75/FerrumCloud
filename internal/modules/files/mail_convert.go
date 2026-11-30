package files

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Umwandlung einer Mail in PDF und Anhänge über das Hilfsprogramm mail2pdf.py (docker/), das
// die Umwandlung aus Patricks Projekt mail-pdf-bridge übernimmt und WeasyPrint nutzt. Es bekommt
// die Rohdaten auf stdin und schreibt in einen Ordner; auf stdout meldet es als JSON, welche
// Dateien entstanden sind. Aufgerufen ohne Shell und mit Zeitlimit.

// EnvMail2PDF nennt einen anderen Ort für das Hilfsprogramm (sonst mail2pdfDefault).
const EnvMail2PDF = "FERRUMCLOUD_MAIL2PDF"

const mail2pdfDefault = "/usr/local/lib/ferrumcloud/mail2pdf.py"

const mailConvertTimeout = 3 * time.Minute

// mailOutput ist die Antwort des Hilfsprogramms.
type mailOutput struct {
	Subject   string   `json:"subject"`
	MessageID string   `json:"messageId"`
	Files     []string `json:"files"`
}

var errNoMail2PDF = errors.New("mail2pdf is not installed (python3 and WeasyPrint are needed)")

func (m *Module) convertMail(ctx context.Context, raw []byte, outDir string, loadRemote bool) (mailOutput, error) {
	if m.mailConvert != nil {
		return m.mailConvert(ctx, raw, outDir, loadRemote)
	}
	return execMail2PDF(ctx, raw, outDir, loadRemote)
}

func mail2pdfScript() string {
	if p := strings.TrimSpace(os.Getenv(EnvMail2PDF)); p != "" {
		return p
	}
	return mail2pdfDefault
}

// Mail2PDFAvailable sagt, ob Python und das Hilfsprogramm vorhanden sind (für die Oberfläche).
func Mail2PDFAvailable() bool {
	if _, err := exec.LookPath("python3"); err != nil {
		return false
	}
	_, err := os.Stat(mail2pdfScript())
	return err == nil
}

func execMail2PDF(ctx context.Context, raw []byte, outDir string, loadRemote bool) (mailOutput, error) {
	python, err := exec.LookPath("python3")
	if err != nil {
		return mailOutput{}, errNoMail2PDF
	}
	script := mail2pdfScript()
	if _, err := os.Stat(script); err != nil {
		return mailOutput{}, errNoMail2PDF
	}
	ctx, cancel := context.WithTimeout(ctx, mailConvertTimeout)
	defer cancel()
	args := []string{"-I", script, "--out", outDir}
	if loadRemote {
		args = append(args, "--remote-images")
	}
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Stdin = bytes.NewReader(raw)
	var stdout, stderr limitedBuffer
	stdout.max, stderr.max = 1<<20, 8<<10
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + outDir, "LANG=C.UTF-8"}
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		return mailOutput{}, fmt.Errorf("mail2pdf: %v %s", err, msg)
	}
	var out mailOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return mailOutput{}, fmt.Errorf("mail2pdf: unreadable answer: %w", err)
	}
	return out, nil
}

// usersLookup lädt das Konto des Besitzers eines Postfachs.
func (m *Module) usersLookup(ctx context.Context, id int64) (auth.User, error) {
	return auth.NewUsers(m.db).ByID(ctx, id)
}
