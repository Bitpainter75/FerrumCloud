package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("richtig-langes-kennwort")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}
	if !VerifyPassword("richtig-langes-kennwort", hash) {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword("falsches-kennwort", hash) {
		t.Fatal("wrong password accepted")
	}
}

func TestPasswordHashesAreSalted(t *testing.T) {
	a, _ := HashPassword("gleiches-kennwort")
	b, _ := HashPassword("gleiches-kennwort")
	if a == b {
		t.Fatal("two hashes of the same password are identical")
	}
}

func TestVerifyRejectsMalformedHashes(t *testing.T) {
	for _, h := range []string{"", "klartext", "$argon2i$v=19$m=1,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=19$m=0,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=19$m=65536,t=3,p=2$!!!$a2V5"} {
		if VerifyPassword("x", h) {
			t.Fatalf("malformed hash accepted: %q", h)
		}
	}
}

// Prüfwerte aus RFC 6238, Anhang B (SHA-1), auf sechs Stellen gekürzt.
func TestTOTPVectors(t *testing.T) {
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	cases := map[int64]string{
		59:          "287082",
		1111111109:  "081804",
		1111111111:  "050471",
		1234567890:  "005924",
		2000000000:  "279037",
		20000000000: "353130",
	}
	for ts, want := range cases {
		got, err := TOTPCode(secret, time.Unix(ts, 0))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("t=%d: got %s, want %s", ts, got, want)
		}
	}
}

func TestVerifyTOTPWindow(t *testing.T) {
	secret, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	code, _ := TOTPCode(secret, now)

	if c, ok := VerifyTOTP(secret, code, now); !ok || c != now.Unix()/30 {
		t.Fatalf("current code rejected (counter %d)", c)
	}
	if _, ok := VerifyTOTP(secret, code, now.Add(30*time.Second)); !ok {
		t.Fatal("code from the previous window rejected")
	}
	if _, ok := VerifyTOTP(secret, code, now.Add(90*time.Second)); ok {
		t.Fatal("code three windows old accepted")
	}
	if _, ok := VerifyTOTP(secret, code[:3]+" "+code[3:], now); !ok {
		t.Fatal("code with a space in the middle rejected")
	}
	if _, ok := VerifyTOTP(secret, "12345", now); ok {
		t.Fatal("five digit code accepted")
	}
	if _, ok := VerifyTOTP("kein base32!", code, now); ok {
		t.Fatal("invalid secret accepted")
	}
}

func TestTOTPURI(t *testing.T) {
	uri := TOTPURI("FerrumCloud", "admin", "ABCDEF")
	if !strings.HasPrefix(uri, "otpauth://totp/FerrumCloud:admin?") {
		t.Fatalf("unexpected uri: %s", uri)
	}
	for _, part := range []string{"secret=ABCDEF", "issuer=FerrumCloud", "digits=6", "period=30"} {
		if !strings.Contains(uri, part) {
			t.Errorf("uri lacks %s: %s", part, uri)
		}
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := NewLimiter(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !l.Allowed("ip") {
			t.Fatalf("blocked after %d failures", i)
		}
		l.Fail("ip")
	}
	if l.Allowed("ip") {
		t.Fatal("not blocked after three failures")
	}
	if !l.Allowed("other") {
		t.Fatal("other key blocked")
	}
	now = now.Add(time.Minute)
	if !l.Allowed("ip") {
		t.Fatal("still blocked after the window")
	}
	l.Fail("ip")
	l.Reset("ip")
	if _, ok := l.fails["ip"]; ok {
		t.Fatal("reset did not clear the key")
	}
}

func newTestDB(t *testing.T) (*Users, *Sessions) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewUsers(db), NewSessions(db, time.Hour)
}

func TestCreateFirstAdminOnlyOnce(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()

	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	if !u.IsAdmin || !u.TOTPRequired() {
		t.Fatalf("first account is not an admin requiring TOTP: %+v", u)
	}
	if _, err := users.CreateFirstAdmin(ctx, "zweiter", "kennwort-1234"); !errors.Is(err, ErrSetupDone) {
		t.Fatalf("second setup: got %v, want ErrSetupDone", err)
	}
}

func TestCreateFirstAdminConcurrently(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	var mu sync.Mutex
	created := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := users.CreateFirstAdmin(ctx, "admin"+string(rune('a'+i)), "kennwort-1234"); err == nil {
				mu.Lock()
				created++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if n, _ := users.Count(ctx); created != 1 || n != 1 {
		t.Fatalf("created %d admins, %d rows", created, n)
	}
}

func TestCreateValidatesInput(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	if _, err := users.Create(ctx, "mit leerzeichen", "kennwort-1234", false); !errors.Is(err, ErrInvalidUsername) {
		t.Fatalf("got %v", err)
	}
	if _, err := users.Create(ctx, "kurz", "123", false); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("got %v", err)
	}
	if _, err := users.Create(ctx, "Anna", "kennwort-1234", false); err != nil {
		t.Fatal(err)
	}
	if _, err := users.Create(ctx, "anna", "kennwort-1234", false); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("username case-insensitive duplicate: got %v", err)
	}
	if u, err := users.ByName(ctx, "ANNA"); err != nil || u.Username != "Anna" {
		t.Fatalf("lookup ignoring case failed: %v", err)
	}
}

func TestTOTPEnableAndReplay(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")

	if err := users.EnableTOTP(ctx, u.ID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("enable without pending secret: got %v", err)
	}
	if err := users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ"); err != nil {
		t.Fatal(err)
	}
	if err := users.EnableTOTP(ctx, u.ID, 100); err != nil {
		t.Fatal(err)
	}
	u, _ = users.ByID(ctx, u.ID)
	if !u.TOTPEnabled || u.TOTPSecret != "GEZDGNBVGY3TQOJQ" || u.TOTPPending != "" || u.TOTPRequired() {
		t.Fatalf("TOTP not enabled correctly: %+v", u)
	}
	if ok, _ := users.UseTOTPCounter(ctx, u.ID, 100); ok {
		t.Fatal("counter used for enabling accepted again")
	}
	if ok, _ := users.UseTOTPCounter(ctx, u.ID, 101); !ok {
		t.Fatal("next counter rejected")
	}
	if ok, _ := users.UseTOTPCounter(ctx, u.ID, 101); ok {
		t.Fatal("replayed counter accepted")
	}
}

func TestSessions(t *testing.T) {
	users, sessions := newTestDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")

	now := time.Unix(10_000, 0)
	sessions.now = func() time.Time { return now }

	token, err := sessions.Create(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sessions.Lookup(ctx, token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("lookup failed: %v", err)
	}
	if _, err := sessions.Lookup(ctx, token+"x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown token: got %v", err)
	}
	if _, err := sessions.Lookup(ctx, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty token: got %v", err)
	}

	now = now.Add(2 * time.Hour)
	if _, err := sessions.Lookup(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session still valid: %v", err)
	}
	if n, err := sessions.DeleteExpired(ctx); err != nil || n != 1 {
		t.Fatalf("DeleteExpired = %d, %v", n, err)
	}

	now = time.Unix(10_000, 0)
	token, _ = sessions.Create(ctx, u.ID)
	if err := sessions.Delete(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Lookup(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatal("deleted session still valid")
	}
}

func TestUserContext(t *testing.T) {
	if _, ok := UserFrom(context.Background()); ok {
		t.Fatal("user found in empty context")
	}
	ctx := WithUser(context.Background(), User{ID: 7})
	if u, ok := UserFrom(ctx); !ok || u.ID != 7 {
		t.Fatal("user not found in context")
	}
}
