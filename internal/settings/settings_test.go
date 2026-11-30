package settings

import (
	"context"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func TestStore(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db)
	ctx := context.Background()

	if s.String(ctx, "cfg.x", "vorgabe") != "vorgabe" || s.Int(ctx, "cfg.n", 7) != 7 {
		t.Fatal("fallbacks not used")
	}
	if err := s.Set(ctx, "cfg.n", "30"); err != nil {
		t.Fatal(err)
	}
	if s.Int(ctx, "cfg.n", 7) != 30 {
		t.Fatal("value not stored")
	}
	s.Set(ctx, "cfg.n", "kaputt")
	if s.Int(ctx, "cfg.n", 7) != 7 {
		t.Fatal("non-number should fall back")
	}
	s.Delete(ctx, "cfg.n")
	if s.Int(ctx, "cfg.n", 7) != 7 {
		t.Fatal("delete did not restore the default")
	}
	if s.Set(ctx, "", "x") == nil {
		t.Fatal("empty key accepted")
	}
}
