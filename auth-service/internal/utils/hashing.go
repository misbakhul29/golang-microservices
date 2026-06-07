package utils

import (
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	memory      uint32 = 65536
	argonTime   uint32 = 1
	parallelism uint8  = 4
	hashLen     uint32 = 32
)

func HashPassword(password string, salt string) (string, error) {
	hashedPassword := argon2.IDKey([]byte(password), []byte(salt), argonTime, memory, parallelism, hashLen)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%x", salt, hashedPassword), nil
}

func VerifyPassword(password, hash string, salt string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid hash format")
	}

	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &argonTime, &parallelism)
	if err != nil {
		return false, err
	}

	parsedSalt := parts[4]

	hashBytes, err := hex.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	computedHash := argon2.IDKey([]byte(password), []byte(parsedSalt), argonTime, memory, parallelism, hashLen)

	return subtle.ConstantTimeCompare(computedHash, hashBytes) == 1, nil
}
