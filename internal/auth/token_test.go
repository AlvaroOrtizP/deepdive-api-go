package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func secretOf(length int) string {
	buf := make([]byte, length)
	for i := range buf {
		buf[i] = 'a'
	}
	return string(buf)
}

func TestSigningAlgorithmPorLongitud(t *testing.T) {
	cases := []struct {
		length int
		want   string
	}{
		{length: 32, want: algHS256},
		{length: 48, want: algHS384},
		{length: 64, want: algHS512},
	}

	for _, tc := range cases {
		svc := NewTokenService(secretOf(tc.length), time.Hour, time.Hour)
		token, err := svc.GenerateAccessToken("user", []string{"ROLE_USER"})
		if err != nil {
			t.Fatalf("length %d: unexpected error: %v", tc.length, err)
		}
		header := decodeHeader(t, token)
		if header != tc.want {
			t.Errorf("length %d: alg got %q, want %q", tc.length, header, tc.want)
		}
	}
}

func TestParseAceptaHS256HS384YHS512(t *testing.T) {
	for _, length := range []int{32, 48, 64} {
		svc := NewTokenService(secretOf(length), time.Hour, time.Hour)
		token, err := svc.GenerateAccessToken("alice", []string{"ROLE_USER", "ROLE_ADMIN"})
		if err != nil {
			t.Fatalf("length %d: generate: %v", length, err)
		}

		claims, err := svc.Parse(token)
		if err != nil {
			t.Fatalf("length %d: parse: %v", length, err)
		}
		if claims.Subject != "alice" {
			t.Errorf("length %d: subject got %q", length, claims.Subject)
		}
		if len(claims.Roles) != 2 || claims.Roles[0] != "ROLE_USER" || claims.Roles[1] != "ROLE_ADMIN" {
			t.Errorf("length %d: roles got %v", length, claims.Roles)
		}
	}
}

func TestParseRechazaTokenExpirado(t *testing.T) {
	svc := NewTokenService(secretOf(32), time.Minute, time.Hour)
	base := time.Unix(1_700_000_000, 0)
	svc.now = func() time.Time { return base }

	token, err := svc.GenerateAccessToken("alice", []string{"ROLE_USER"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	svc.now = func() time.Time { return base.Add(2 * time.Minute) }
	if _, err := svc.Parse(token); err != ErrInvalidToken {
		t.Fatalf("expired token: got %v, want ErrInvalidToken", err)
	}
}

func TestParseRechazaFirmaManipulada(t *testing.T) {
	svc := NewTokenService(secretOf(32), time.Hour, time.Hour)
	token, err := svc.GenerateAccessToken("alice", []string{"ROLE_USER"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	parts := strings.Split(token, ".")
	payload := strings.TrimRight(base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"evil","roles":["ROLE_ADMIN"],"iat":1,"exp":9999999999}`)), "=")
	tampered := parts[0] + "." + payload + "." + parts[2]

	if _, err := svc.Parse(tampered); err != ErrInvalidToken {
		t.Fatalf("tampered token: got %v, want ErrInvalidToken", err)
	}
}

func TestParseRechazaTokenSinTresPartes(t *testing.T) {
	svc := NewTokenService(secretOf(32), time.Hour, time.Hour)
	for _, token := range []string{"", "a", "a.b", "a.b.c.d"} {
		if _, err := svc.Parse(token); err != ErrInvalidToken {
			t.Errorf("token %q: got %v, want ErrInvalidToken", token, err)
		}
	}
}

func TestHashTokenEsSHA256Hexadecimal(t *testing.T) {
	svc := NewTokenService(secretOf(32), time.Hour, time.Hour)
	got := svc.HashToken("abc")
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Fatalf("hash got %q, want %q", got, want)
	}
}

func decodeHeader(t *testing.T, token string) string {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token does not have 3 parts: %q", token)
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode header: %v", err)
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		t.Fatalf("unmarshal header: %v", err)
	}
	return header.Alg
}
