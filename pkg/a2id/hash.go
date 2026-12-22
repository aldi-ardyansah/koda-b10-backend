package a2id

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory  = 64 * 1024
	time    = 2
	threads = 1
	keyLen  = 32
	saltLen = 16
)

var ErrInvalidHash = errors.New("invalid password hash")

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		time,
		threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func ComparePassword(encodedHash, password string) error {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return ErrInvalidHash
	}

	version, err := strconv.Atoi(strings.TrimPrefix(parts[2], "v="))
	if err != nil || version != argon2.Version {
		return ErrInvalidHash
	}

	var hashMemory, hashTime uint32
	var hashThreads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &hashMemory, &hashTime, &hashThreads); err != nil {
		return ErrInvalidHash
	}
	// Reject unreasonable parameters before allocating memory.
	if hashMemory < 8*1024 || hashMemory > 256*1024 || hashTime < 1 || hashTime > 10 || hashThreads < 1 || hashThreads > 8 {
		return ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return ErrInvalidHash
	}
	originalHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(originalHash) == 0 {
		return ErrInvalidHash
	}

	candidate := argon2.IDKey([]byte(password), salt, hashTime, hashMemory, hashThreads, uint32(len(originalHash)))
	if subtle.ConstantTimeCompare(originalHash, candidate) != 1 {
		return errors.New("password does not match")
	}
	return nil
}
