package token

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/dreammnck/hivemind-common/validator"
)

type Alg string

const (
	RS256 Alg = "RS256"
	ES256 Alg = "ES256"
	HS512 Alg = "HS512"
)

const (
	typ = "JWT"
)

type Claims struct {
	Sub string `json:"sub"` // subject
	Iss string `json:"iss"` // issuer
	Aud string `json:"aud"` // audience
	Exp int64  `json:"exp"` // expiration time
	Iat int64  `json:"iat"` // issued at
	Jti string `json:"jti"` // unique identifier for the token

	// Add any other claims you need
	OrganizationID string `json:"organizationID"`
	MemberRole     string `json:"memberRole"`
}

type JWTSignerConfig struct {
	PrivateKey string `validate:"required"`
	Alg        string `validate:"required"`

	Issuer   string        `validate:"required"`
	Audience string        `validate:"required"`
	Expire   time.Duration `validate:"required"`
}

type JWTSigner interface {
	SignRS256(payload Claims) (string, error)
	SignES256(payload Claims) (string, error)
}

var _ JWTSigner = (*jwtSigner)(nil)

type jwtSigner struct {
	rsaPrivateKey   *rsa.PrivateKey
	ecdsaPrivateKey *ecdsa.PrivateKey
	alg             string

	issuer   string
	audience string
	expire   time.Duration
}

func NewJWTSigner(config JWTSignerConfig) (JWTSigner, error) {
	if err := validator.Validate(config); err != nil {
		return nil, err
	}

	switch config.Alg {
	case string(RS256):
		privKey, err := loadRS256PrivateKey([]byte(config.PrivateKey))
		if err != nil {
			return nil, fmt.Errorf("load private key: %w", err)
		}
		return &jwtSigner{
			rsaPrivateKey: privKey,
			alg:           config.Alg,
			issuer:        config.Issuer,
			audience:      config.Audience,
			expire:        config.Expire,
		}, nil
	case string(ES256):
		privKey, err := loadES256PrivateKey([]byte(config.PrivateKey))
		if err != nil {
			return nil, fmt.Errorf("load private key: %w", err)
		}
		return &jwtSigner{
			ecdsaPrivateKey: privKey,
			alg:             config.Alg,
			issuer:          config.Issuer,
			audience:        config.Audience,
			expire:          config.Expire,
		}, nil
	default:
		return nil, fmt.Errorf("invalid algorithm: %s", config.Alg)
	}
}

// MustNewJWTSigner is a convenience wrapper that panics on error.
func MustNewJWTSigner(config JWTSignerConfig) JWTSigner {
	s, err := NewJWTSigner(config)
	if err != nil {
		panic(err)
	}
	return s
}

func (j *jwtSigner) SignRS256(payload Claims) (string, error) {
	if j.rsaPrivateKey == nil {
		return "", fmt.Errorf("private key not set")
	}

	header := map[string]string{
		"alg": j.alg,
		"typ": typ,
	}

	now := time.Now()
	exp := now.Add(j.expire)

	payload.Iat = now.Unix()
	payload.Exp = exp.Unix()
	payload.Iss = j.issuer
	payload.Aud = j.audience
	// other claims can be set here

	headerJSON, _ := json.Marshal(header)
	payloadJSON, _ := json.Marshal(payload)

	signed := base64URLEncode(headerJSON) + "." + base64URLEncode(payloadJSON)

	hashed := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, j.rsaPrivateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", fmt.Errorf("sign error: %w", err)
	}

	return signed + "." + base64URLEncode(sig), nil
}

func (j *jwtSigner) SignES256(payload Claims) (string, error) {
	if j.ecdsaPrivateKey == nil {
		return "", fmt.Errorf("private key not set")
	}

	header := map[string]string{
		"alg": j.alg,
		"typ": typ,
	}

	now := time.Now()
	exp := now.Add(j.expire)

	payload.Iat = now.Unix()
	payload.Exp = exp.Unix()
	payload.Iss = j.issuer
	payload.Aud = j.audience
	// other claims can be set here

	// Encode header and claims
	headerJson, _ := json.Marshal(header)
	claimsJson, _ := json.Marshal(payload)

	encodedHeader := base64.RawURLEncoding.EncodeToString(headerJson)
	encodedPayload := base64.RawURLEncoding.EncodeToString(claimsJson)
	signedData := encodedHeader + "." + encodedPayload

	// Sign using SHA256
	hash := sha256.Sum256([]byte(signedData))
	r, s, err := ecdsa.Sign(rand.Reader, j.ecdsaPrivateKey, hash[:])
	if err != nil {
		return "", err
	}

	// Encode R||S as 64-byte raw signature
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	rPadded := append(make([]byte, 32-len(rBytes)), rBytes...)
	sPadded := append(make([]byte, 32-len(sBytes)), sBytes...)
	signature := append(rPadded, sPadded...)

	encodedSig := base64.RawURLEncoding.EncodeToString(signature)
	return signedData + "." + encodedSig, nil
}

type JWTVerifierConfig struct {
	PublicKey string `validate:"required"`
	Alg       string `validate:"required"`
}

type JWTVerifier interface {
	VerifySignatureRS256(token string) error
	VerifySignatureES256(token string) error
	VerifySignatureHS512(token string) error
}

var _ JWTVerifier = (*jwtVerifier)(nil)

type jwtVerifier struct {
	rsaPublicKey   *rsa.PublicKey
	ecdsaPublicKey *ecdsa.PublicKey
	hmacKey        []byte
}

func NewJWTVerifier(config JWTVerifierConfig) (JWTVerifier, error) {
	if err := validator.Validate(config); err != nil {
		return nil, err
	}

	switch config.Alg {
	case string(RS256):
		pubKey, err := loadRS256PublicKey([]byte(config.PublicKey))
		if err != nil {
			return nil, fmt.Errorf("load public key: %w", err)
		}
		return &jwtVerifier{
			rsaPublicKey:   pubKey,
			ecdsaPublicKey: nil,
			hmacKey:        nil,
		}, nil
	case string(ES256):
		pubKey, err := loadES256PublicKey([]byte(config.PublicKey))
		if err != nil {
			return nil, fmt.Errorf("load public key: %w", err)
		}
		return &jwtVerifier{
			rsaPublicKey:   nil,
			ecdsaPublicKey: pubKey,
			hmacKey:        nil,
		}, nil
	case string(HS512):
		return &jwtVerifier{
			rsaPublicKey:   nil,
			ecdsaPublicKey: nil,
			hmacKey:        []byte(config.PublicKey),
		}, nil
	default:
		return nil, fmt.Errorf("invalid algorithm: %s", config.Alg)
	}
}

// MustNewJWTVerifier is a convenience wrapper that panics on error.
func MustNewJWTVerifier(config JWTVerifierConfig) JWTVerifier {
	v, err := NewJWTVerifier(config)
	if err != nil {
		panic(err)
	}
	return v
}

func (j *jwtVerifier) VerifySignatureHS512(token string) error {
	if j.hmacKey == nil {
		return fmt.Errorf("HMAC key not set")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid JWT format")
	}

	message := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}

	mac := hmac.New(sha512.New, j.hmacKey)
	mac.Write([]byte(message))
	expectedSignature := mac.Sum(nil)

	if !hmac.Equal(signature, expectedSignature) {
		return fmt.Errorf("invalid signature")
	}

	return nil
}

func (j *jwtVerifier) VerifySignatureRS256(token string) error {
	if j.rsaPublicKey == nil {
		return fmt.Errorf("public key not set")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid JWT format")
	}

	signed := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}

	hashed := sha256.Sum256([]byte(signed))
	if err := rsa.VerifyPKCS1v15(j.rsaPublicKey, crypto.SHA256, hashed[:], sig); err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	return nil
}

func (j *jwtVerifier) VerifySignatureES256(token string) error {
	if j.ecdsaPublicKey == nil {
		return fmt.Errorf("public key not set")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid token format")
	}

	message := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}
	if len(signature) != 64 {
		return fmt.Errorf("invalid signature length")
	}

	// Split R||S
	r := new(big.Int).SetBytes(signature[:32])
	s := new(big.Int).SetBytes(signature[32:])
	hash := sha256.Sum256([]byte(message))

	if valid := ecdsa.Verify(j.ecdsaPublicKey, hash[:], r, s); !valid {
		return fmt.Errorf("invalid signature")
	}

	return nil
}

type JWTParserConfig struct {
	Issuer   string `validate:"required"`
	Audience string `validate:"required"`
}

type JWTParser interface {
	ParseToken(token string) (*Claims, error)
	ValidateClaims(payload *Claims) error
}

var _ JWTParser = (*jwtParser)(nil)

type jwtParser struct {
	issuer   string
	audience string
}

func NewJWTParser(config JWTParserConfig) (JWTParser, error) {
	if err := validator.Validate(config); err != nil {
		return nil, err
	}
	return &jwtParser{
		issuer:   config.Issuer,
		audience: config.Audience,
	}, nil
}

// MustNewJWTParser is a convenience wrapper that panics on error.
func MustNewJWTParser(config JWTParserConfig) JWTParser {
	p, err := NewJWTParser(config)
	if err != nil {
		panic(err)
	}
	return p
}

func (j *jwtParser) ParseToken(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	payloadSegment := parts[1]
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadSegment)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error: %w", err)
	}

	payload := &Claims{}
	if err := json.Unmarshal(payloadBytes, payload); err != nil {
		return nil, fmt.Errorf("JSON unmarshal error: %w", err)
	}

	return payload, nil
}

func (j *jwtParser) ValidateClaims(payload *Claims) error {
	now := time.Now().Unix()

	if payload.Exp < now {
		return fmt.Errorf("token expired")
	}
	if payload.Iat > now {
		return fmt.Errorf("token not yet valid")
	}
	if payload.Iss != j.issuer {
		return fmt.Errorf("invalid issuer")
	}
	if j.audience != "" && payload.Aud != j.audience {
		return fmt.Errorf("invalid audience")
	}
	// Add any other claim validations you need

	return nil
}

func loadRS256PrivateKey(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "RSA PRIVATE KEY" {
		return nil, fmt.Errorf("invalid PEM block for private key")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// LoadES256PrivateKey takes a PEM-encoded ECDSA private key (ES256) string and returns an *ecdsa.PrivateKey.
func loadES256PrivateKey(data []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("failed to decode PEM block containing the private key")
	}

	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EC private key: %w", err)
	}

	// Optional: validate the key is actually using P-256
	if key.Curve.Params().Name != "P-256" {
		return nil, fmt.Errorf("invalid curve: expected P-256 but got %s", key.Curve.Params().Name)
	}

	return key, nil
}

func loadRS256PublicKey(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("invalid PEM block for public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}
	return rsaPub, nil
}

func loadES256PublicKey(data []byte) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("failed to decode PEM block containing the public key")
	}

	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	pubKey, ok := pubInterface.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("not an ECDSA public key")
	}

	// Optional: verify it's using P-256
	if pubKey.Curve.Params().Name != "P-256" {
		return nil, fmt.Errorf("invalid curve: expected P-256 but got %s", pubKey.Curve.Params().Name)
	}

	return pubKey, nil
}

func base64URLEncode(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}
