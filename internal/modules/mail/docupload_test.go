package mail

import (
	"context"
	"errors"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// fakeLibrary gibt Konto 1 das Dokument 5 frei; alles andere gibt es für niemanden.
type fakeLibrary struct{}

func (fakeLibrary) ReadFileAs(ctx context.Context, u auth.User, areaID int64, p string, max int64) (string, []byte, error) {
	return "", nil, errors.New("not found")
}

func (fakeLibrary) ReadDocumentAs(ctx context.Context, u auth.User, docID int64, max int64) (string, []byte, error) {
	switch {
	case u.ID == 1 && docID == 5:
		return "Rechnung.pdf", []byte("%PDF rechnung"), nil
	case u.ID == 1 && docID == 6:
		return "", nil, files.ErrFileTooLarge
	}
	return "", nil, errors.New("not found")
}

// TestUploadFromDocument: "Aus den Dokumenten" legt die Datei als Anhang ab; ohne Recht 404.
func TestUploadFromDocument(t *testing.T) {
	e := newEnv(t)
	e.m.SetLibrary(fakeLibrary{})
	r := e.do(1, "POST", "/uploads/docs", map[string]any{"id": 5})
	if r.code != 201 {
		t.Fatalf("upload from doc: %d %s", r.code, r.body)
	}
	var info struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	r.decode(t, &info)
	if info.ID == "" || info.Name != "Rechnung.pdf" || info.Size != int64(len("%PDF rechnung")) {
		t.Fatalf("info %+v", info)
	}
	if r := e.do(2, "POST", "/uploads/docs", map[string]any{"id": 5}); r.code != 404 {
		t.Fatalf("without level: %d %s", r.code, r.body)
	}
	if r := e.do(1, "POST", "/uploads/docs", map[string]any{"id": 6}); r.code != 413 {
		t.Fatalf("too large: %d %s", r.code, r.body)
	}
}
