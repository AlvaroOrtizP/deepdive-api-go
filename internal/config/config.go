// Package config carga la configuración del API Go desde variables de entorno
// y, en desarrollo, desde un fichero .env (sin sobrescribir el entorno).
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultPort           = "8080"
	defaultJWTSecret      = "change-me-to-a-secure-32-char-secret-key-for-dev-only"
	defaultMaxFileSize    = int64(10 * 1024 * 1024)
	defaultMaxRequestSize = int64(12 * 1024 * 1024)
	defaultReadHeaderTO   = 10 * time.Second
	minJWTSecretLength    = 32
)

// Config agrupa toda la configuración de la aplicación.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Cookie   CookieConfig
	CORS     CORSConfig
	Security SecurityConfig
	Upload   UploadConfig
	Supabase SupabaseConfig
}

// ServerConfig controla el listener HTTP.
type ServerConfig struct {
	Port              string
	ReadHeaderTimeout time.Duration
}

// DatabaseConfig guarda el DSN final y las credenciales sin fragmentar.
type DatabaseConfig struct {
	URL      string
	Username string
	Password string
}

// JWTConfig controla la firma HMAC y las vigencias de access/refresh token.
type JWTConfig struct {
	Secret            string
	Expiration        time.Duration
	RefreshExpiration time.Duration
}

// CookieConfig contiene los atributos de la cookie refresh_token. Domain se
// mantiene solo de forma informativa porque D8 exige no fijar Domain.
type CookieConfig struct {
	Name     string
	Domain   string
	Secure   bool
	HTTPOnly bool
	SameSite string
	Path     string
}

// CORSConfig contiene los orígenes permitidos por el middleware HTTP.
type CORSConfig struct {
	AllowedOrigins []string
}

// SecurityConfig refleja los flags de seguridad del API Java.
type SecurityConfig struct {
	Enabled                     bool
	LocalAuthBypass             bool
	LocalAuthBypassLoopbackOnly bool
	Profile                     string
}

// UploadConfig guarda los límites de subida en bytes.
type UploadConfig struct {
	MaxFileSizeBytes    int64
	MaxRequestSizeBytes int64
}

// SupabaseConfig apunta al Storage usado en la Fase 10.
type SupabaseConfig struct {
	URL string
	Key string
}

// Load lee la configuración del entorno. godotenv.Load no sobrescribe las
// variables ya definidas, y su error se ignora porque .env es opcional.
func Load() (*Config, error) {
	_ = godotenv.Load()

	dsn, err := buildDSN()
	if err != nil {
		return nil, err
	}

	secret := getenv("JWT_SECRET", defaultJWTSecret)
	if len(secret) < minJWTSecretLength {
		return nil, fmt.Errorf("JWT_SECRET debe tener al menos %d caracteres", minJWTSecretLength)
	}

	supabaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	supabaseKey := strings.TrimSpace(os.Getenv("SUPABASE_KEY"))
	if supabaseURL == "" || supabaseKey == "" {
		return nil, fmt.Errorf("SUPABASE_URL y SUPABASE_KEY son obligatorias")
	}

	profile := strings.TrimSpace(os.Getenv("APP_PROFILE"))
	if profile == "" {
		profile = strings.TrimSpace(os.Getenv("SPRING_PROFILES_ACTIVE"))
	}
	localBypass := getenvBool("LOCAL_AUTH_BYPASS", false)
	if localBypass && profile != "local" {
		return nil, fmt.Errorf("LOCAL_AUTH_BYPASS=true solo se permite con el perfil 'local' activo (APP_PROFILE=local)")
	}

	return &Config{
		Server: ServerConfig{
			Port:              getenv("PORT", defaultPort),
			ReadHeaderTimeout: defaultReadHeaderTO,
		},
		Database: DatabaseConfig{
			URL:      dsn,
			Username: os.Getenv("DB_USERNAME"),
			Password: os.Getenv("DB_PASSWORD"),
		},
		JWT: JWTConfig{
			Secret:            secret,
			Expiration:        getenvDurationMs("JWT_EXPIRATION", 24*time.Hour),
			RefreshExpiration: getenvDurationMs("JWT_REFRESH_EXPIRATION", 7*24*time.Hour),
		},
		Cookie: CookieConfig{
			Name:     getenv("JWT_COOKIE_NAME", "refresh_token"),
			Domain:   getenv("JWT_COOKIE_DOMAIN", "localhost"),
			Secure:   getenvBool("JWT_COOKIE_SECURE", true),
			HTTPOnly: getenvBool("JWT_COOKIE_HTTP_ONLY", true),
			SameSite: getenv("JWT_COOKIE_SAME_SITE", "None"),
			Path:     getenv("JWT_COOKIE_PATH", "/auth"),
		},
		CORS: CORSConfig{
			AllowedOrigins: getenvList("CORS_ALLOWED_ORIGINS", []string{
				"http://localhost:4200",
				"http://localhost:80",
			}),
		},
		Security: SecurityConfig{
			Enabled:                     getenvBool("SECURITY_ENABLED", true),
			LocalAuthBypass:             localBypass,
			LocalAuthBypassLoopbackOnly: getenvBool("LOCAL_AUTH_BYPASS_LOOPBACK_ONLY", true),
			Profile:                     profile,
		},
		Upload: UploadConfig{
			MaxFileSizeBytes:    getenvSize("MAX_FILE_SIZE", defaultMaxFileSize),
			MaxRequestSizeBytes: getenvSize("MAX_REQUEST_SIZE", defaultMaxRequestSize),
		},
		Supabase: SupabaseConfig{
			URL: supabaseURL,
			Key: supabaseKey,
		},
	}, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getenvDurationMs(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return fallback
	}
	return time.Duration(n) * time.Millisecond
}

func getenvSize(key string, fallback int64) int64 {
	v := strings.ToUpper(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}

	multipliers := map[string]int64{
		"B":  1,
		"KB": 1024,
		"MB": 1024 * 1024,
		"GB": 1024 * 1024 * 1024,
	}
	for suffix, multiplier := range multipliers {
		if !strings.HasSuffix(v, suffix) {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(v, suffix)), 10, 64)
		if err == nil && n > 0 {
			return n * multiplier
		}
	}

	n, err := strconv.ParseInt(v, 10, 64)
	if err == nil && n > 0 {
		return n
	}
	return fallback
}

func getenvList(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

// buildDSN compone la URL final de PostgreSQL a partir de URL (base) y
// DB_USERNAME/DB_PASSWORD. Si no hay URL, devuelve "" y la API arranca sin BD.
func buildDSN() (string, error) {
	base := normalizeURL(strings.TrimSpace(os.Getenv("URL")))
	user := os.Getenv("DB_USERNAME")
	pass := os.Getenv("DB_PASSWORD")

	if base == "" {
		if user != "" || pass != "" {
			return "", fmt.Errorf("DB_USERNAME/DB_PASSWORD definidas pero falta URL")
		}
		return "", nil
	}

	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("URL de base de datos inválida: %w", err)
	}
	if u.Scheme == "" {
		u.Scheme = "postgres"
	}
	if user != "" || pass != "" {
		if pass == "" {
			u.User = url.User(user)
		} else {
			u.User = url.UserPassword(user, pass)
		}
	}

	dsn := u.String()
	if err := validateDSN(dsn); err != nil {
		return "", err
	}
	return dsn, nil
}

// normalizeURL quita el prefijo jdbc: y los parámetros exclusivos del driver
// JDBC que pgx rechazaría como runtime parameters.
func normalizeURL(s string) string {
	if !strings.HasPrefix(s, "jdbc:") {
		return s
	}
	base := strings.TrimPrefix(s, "jdbc:")
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	q := u.Query()
	for _, k := range jdbcOnlyParams {
		q.Del(k)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

var jdbcOnlyParams = []string{
	"prepareThreshold", "connectTimeout", "socketTimeout", "loginTimeout",
	"tcpKeepAlive", "currentSchema", "ApplicationName", "ssl", "useSSL",
	"sslfactory", "allowPublicKeyRetrieval", "driverClassName",
}

func validateDSN(dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("URL de base de datos inválida: %w", err)
	}
	if u.Host == "" {
		return fmt.Errorf("URL de base de datos incompleta: falta el host. Formato esperado: postgres://HOST:PUERTO/BASE?params... (revisa la variable URL)")
	}
	if name := strings.TrimPrefix(u.Path, "/"); name == "" {
		return fmt.Errorf("URL de base de datos incompleta: falta el nombre de la base de datos. Formato esperado: postgres://HOST:PUERTO/BASE?params... (revisa la variable URL)")
	}
	return nil
}
