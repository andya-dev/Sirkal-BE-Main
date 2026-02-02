package helpers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"main/server/core/model"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/argon2"
)

const (
	UserContextKey = "user_context"
	RequestIDKey   = "request_id"
)

func MetadataFromContext(ctx *fiber.Ctx) *model.UserContext {
	val := ctx.Locals(UserContextKey)
	if val == nil {
		return nil
	}

	user, ok := val.(*model.UserContext)
	if !ok {
		return nil
	}

	return user
}

func RequestIDFromContext(ctx *fiber.Ctx) string {
	if id, ok := ctx.Locals(RequestIDKey).(string); ok {
		return id
	}
	return ""
}

func Match(password string, encodedHash string) bool {
	// format:
	// $argon2i$v=19$m=65536,t=3,p=2$<salt>$<hash>

	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false
	}

	// params
	var memory uint32
	var time uint32
	var threads uint8

	_, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&memory,
		&time,
		&threads,
	)
	if err != nil {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}

	// re-hash input password
	computed := argon2.Key(
		[]byte(password),
		salt,
		time,
		memory,
		threads,
		uint32(len(hash)),
	)

	// constant-time compare (anti timing attack)
	return subtle.ConstantTimeCompare(hash, computed) == 1
}

func Hash(password string) (string, error) {
	// Argon2i params
	var (
		memory  uint32 = 64 * 1024
		time    uint32 = 3
		threads uint8  = 2
		keyLen  uint32 = 32
	)

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.Key(
		[]byte(password),
		salt,
		time,
		memory,
		threads,
		keyLen,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf(
		"$argon2i$v=19$m=%d,t=%d,p=%d$%s$%s",
		memory,
		time,
		threads,
		b64Salt,
		b64Hash,
	)

	return encoded, nil
}

func GenerateCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
