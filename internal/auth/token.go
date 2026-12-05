// Package auth implementa la autenticacion JWT, el rate limit de login y los
// casos de uso de sesion (login, refresh, logout, perfil y cambio de password).
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"strings"
	"time"
)

// ErrInvalidToken se devuelve cuando un JWT no se puede verificar, ha expirado
// o no tiene el formato esperado.
var ErrInvalidToken = errors.New("invalid token")

const (
	algHS256 = "HS256"
	algHS384 = "HS384"
	algHS512 = "HS512"
)

// Claims contiene los datos de un access token ya verificado.
type Claims struct {
	Subject   string
	Roles     []string
	ExpiresAt time.Time
}

// TokenService firma y verifica JWT HMAC. El algoritmo de firma se elige por la
// longitud de la clave (igual que JJWT) y al verificar se respeta el alg del
// header, aceptando HS256, HS384 y HS512 (D7).
type TokenService struct {
	secret            []byte
	expiration        time.Duration
	refreshExpiration time.Duration
	now               func() time.Time
}

// NewTokenService construye el servicio de tokens con la clave y vigencias dadas.
func NewTokenService(secret string, expiration, refreshExpiration time.Duration) *TokenService {
	return &TokenService{
		secret:            []byte(secret),
		expiration:        expiration,
		refreshExpiration: refreshExpiration,
		now:               time.Now,
	}
}

// Expiration devuelve la vigencia del access token (milisegundos en la respuesta).
func (t *TokenService) Expiration() time.Duration { return t.expiration }

// RefreshExpiration devuelve la vigencia del refresh token.
func (t *TokenService) RefreshExpiration() time.Duration { return t.refreshExpiration }

// GenerateAccessToken emite un access token con claims sub, roles, iat y exp.
func (t *TokenService) GenerateAccessToken(subject string, roles []string) (string, error) {
	now := t.now()
	if roles == nil {
		roles = []string{}
	}
	return t.sign(map[string]any{
		"sub":   subject,
		"roles": roles,
		"iat":   now.Unix(),
		"exp":   now.Add(t.expiration).Unix(),
	})
}

// GenerateRefreshToken emite un refresh token con claims jti, sub, iat y exp.
func (t *TokenService) GenerateRefreshToken(subject string) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}
	now := t.now()
	return t.sign(map[string]any{
		"jti": jti,
		"sub": subject,
		"iat": now.Unix(),
		"exp": now.Add(t.refreshExpiration).Unix(),
	})
}

// Parse verifica la firma y la expiracion de un access token y devuelve sus
// claims. Cualquier token malformado, firmado con otra clave o expirado es
// invalido.
func (t *TokenService) Parse(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerRaw, err := decodeSegment(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerRaw, &header); err != nil || !supportedAlg(header.Alg) {
		return nil, ErrInvalidToken
	}

	signature, err := decodeSegment(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	expected := signBytes(header.Alg, t.secret, []byte(parts[0]+"."+parts[1]))
	if !hmac.Equal(signature, expected) {
		return nil, ErrInvalidToken
	}

	payloadRaw, err := decodeSegment(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var payload struct {
		Sub   string   `json:"sub"`
		Roles []string `json:"roles"`
		Exp   int64    `json:"exp"`
	}
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return nil, ErrInvalidToken
	}
	if payload.Sub == "" || payload.Exp == 0 {
		return nil, ErrInvalidToken
	}

	expiresAt := time.Unix(payload.Exp, 0)
	if !expiresAt.After(t.now()) {
		return nil, ErrInvalidToken
	}

	return &Claims{Subject: payload.Sub, Roles: payload.Roles, ExpiresAt: expiresAt}, nil
}

// HashToken devuelve SHA-256 en hexadecimal, el formato que guarda la tabla
// refresh_token (igual que JwtService.hashToken de Java).
func (t *TokenService) HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (t *TokenService) sign(claims map[string]any) (string, error) {
	alg := t.signingAlgorithm()
	headerJSON, err := json.Marshal(map[string]string{"alg": alg})
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signingInput := encodeSegment(headerJSON) + "." + encodeSegment(claimsJSON)
	signature := signBytes(alg, t.secret, []byte(signingInput))
	return signingInput + "." + encodeSegment(signature), nil
}

// signingAlgorithm replica Keys.hmacShaKeyFor: el algoritmo mas fuerte que
// admite el tamano de la clave.
func (t *TokenService) signingAlgorithm() string {
	switch size := len(t.secret); {
	case size >= 64:
		return algHS512
	case size >= 48:
		return algHS384
	default:
		return algHS256
	}
}

func supportedAlg(alg string) bool {
	return alg == algHS256 || alg == algHS384 || alg == algHS512
}

func hashFunc(alg string) func() hash.Hash {
	switch alg {
	case algHS512:
		return sha512.New
	case algHS384:
		return sha512.New384
	default:
		return sha256.New
	}
}

func signBytes(alg string, secret, data []byte) []byte {
	mac := hmac.New(hashFunc(alg), secret)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func encodeSegment(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeSegment(segment string) ([]byte, error) {
	if raw, err := base64.RawURLEncoding.DecodeString(segment); err == nil {
		return raw, nil
	}
	return base64.URLEncoding.DecodeString(segment)
}

func newJTI() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
