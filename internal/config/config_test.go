package config

import (
	"strings"
	"testing"
	"time"
)

func baseEnv(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"URL":                             "",
		"DB_USERNAME":                     "",
		"DB_PASSWORD":                     "",
		"JWT_SECRET":                      "dev-only-secret-con-al-menos-32-caracteres",
		"SUPABASE_URL":                    "http://localhost:54321",
		"SUPABASE_KEY":                    "dummy-local-parity-key",
		"PORT":                            "",
		"JWT_EXPIRATION":                  "",
		"JWT_REFRESH_EXPIRATION":          "",
		"CORS_ALLOWED_ORIGINS":            "",
		"SECURITY_ENABLED":                "",
		"LOCAL_AUTH_BYPASS":               "",
		"LOCAL_AUTH_BYPASS_LOOPBACK_ONLY": "",
		"APP_PROFILE":                     "",
		"MAX_FILE_SIZE":                   "",
		"MAX_REQUEST_SIZE":                "",
		"JWT_COOKIE_DOMAIN":               "",
	} {
		t.Setenv(k, v)
	}
}

func TestBuildDSN_JdbcConCredencialesSeparadas(t *testing.T) {
	baseEnv(t)
	t.Setenv("URL", "jdbc:postgresql://localhost:55432/deepdive_parity?prepareThreshold=0&sslmode=disable")
	t.Setenv("DB_USERNAME", "deepdive")
	t.Setenv("DB_PASSWORD", "p@ss:w0rd")

	dsn, err := buildDSN()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	want := "postgresql://deepdive:p%40ss%3Aw0rd@localhost:55432/deepdive_parity?sslmode=disable"
	if dsn != want {
		t.Errorf("got %q, want %q", dsn, want)
	}
}

func TestBuildDSN_SinURLDevuelveVacio(t *testing.T) {
	baseEnv(t)

	dsn, err := buildDSN()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if dsn != "" {
		t.Errorf("sin URL debe devolver DSN vacío, got %q", dsn)
	}
}

func TestBuildDSN_CredencialesSinURLDanError(t *testing.T) {
	baseEnv(t)
	t.Setenv("DB_USERNAME", "deepdive")
	t.Setenv("DB_PASSWORD", "deepdive")

	if _, err := buildDSN(); err == nil {
		t.Fatal("credenciales sin URL deben dar error")
	}
}

func TestLoad_ConfiguracionPorDefecto(t *testing.T) {
	baseEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cfg.Server.Port != "8080" {
		t.Errorf("Port: got %q, want 8080", cfg.Server.Port)
	}
	if cfg.Server.ReadHeaderTimeout != 10*time.Second {
		t.Errorf("ReadHeaderTimeout: got %v, want 10s", cfg.Server.ReadHeaderTimeout)
	}
	if cfg.JWT.Expiration != 24*time.Hour || cfg.JWT.RefreshExpiration != 7*24*time.Hour {
		t.Errorf("vigencias JWT incorrectas: %v / %v", cfg.JWT.Expiration, cfg.JWT.RefreshExpiration)
	}
	if cfg.Upload.MaxFileSizeBytes != 10*1024*1024 || cfg.Upload.MaxRequestSizeBytes != 12*1024*1024 {
		t.Errorf("límites de upload incorrectos: %d / %d", cfg.Upload.MaxFileSizeBytes, cfg.Upload.MaxRequestSizeBytes)
	}
	if !cfg.Security.Enabled || cfg.Security.LocalAuthBypass || !cfg.Security.LocalAuthBypassLoopbackOnly {
		t.Errorf("security incorrecta: %+v", cfg.Security)
	}
	if cfg.Supabase.URL != "http://localhost:54321" {
		t.Errorf("Supabase.URL: got %q", cfg.Supabase.URL)
	}
}

func TestLoad_LeeTamaniosYTiempos(t *testing.T) {
	baseEnv(t)
	t.Setenv("MAX_FILE_SIZE", "2MB")
	t.Setenv("MAX_REQUEST_SIZE", "4096")
	t.Setenv("JWT_EXPIRATION", "60000")
	t.Setenv("JWT_REFRESH_EXPIRATION", "120000")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://a, http://b")
	t.Setenv("SECURITY_ENABLED", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cfg.Upload.MaxFileSizeBytes != 2*1024*1024 || cfg.Upload.MaxRequestSizeBytes != 4096 {
		t.Errorf("tamaños: got %d / %d", cfg.Upload.MaxFileSizeBytes, cfg.Upload.MaxRequestSizeBytes)
	}
	if cfg.JWT.Expiration != time.Minute || cfg.JWT.RefreshExpiration != 2*time.Minute {
		t.Errorf("tiempos: got %v / %v", cfg.JWT.Expiration, cfg.JWT.RefreshExpiration)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 || cfg.CORS.AllowedOrigins[1] != "http://b" {
		t.Errorf("CORS: got %v", cfg.CORS.AllowedOrigins)
	}
	if cfg.Security.Enabled {
		t.Error("SECURITY_ENABLED=false debe desactivar la seguridad")
	}
}

func TestLoad_JWTSecretCortoDaError(t *testing.T) {
	baseEnv(t)
	t.Setenv("JWT_SECRET", "demasiado-corto")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("esperado error de JWT_SECRET, got %v", err)
	}
}

func TestLoad_SupabaseObligatorio(t *testing.T) {
	baseEnv(t)
	t.Setenv("SUPABASE_KEY", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SUPABASE_KEY") {
		t.Fatalf("esperado error de SUPABASE_KEY, got %v", err)
	}
}
