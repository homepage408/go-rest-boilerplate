package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameter Argon2id yang aman (sesuai rekomendasi OWASP minimal)
const (
	argonTime    = 2         // Jumlah iterasi (pass)
	argonMemory  = 64 * 1024 // Memori 64 MB (dalam KiB)
	argonThreads = 4         // Paralelisme (sesuaikan dengan CPU)
	argonKeyLen  = 32        // Panjang hash output (256-bit)
	argonSaltLen = 16        // Panjang salt (128-bit)
)

// HashPassword menghasilkan hash Argon2id dalam format PHC string.
func HashPassword(password string) (string, error) {
	// 1. Generate salt acak yang aman secara kriptografis
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// 2. Hitung hash Argon2id
	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLen,
	)

	// 3. Encode ke format PHC: $argon2id$v=19$m=65536,t=2,p=4$salt$hash
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// VerifyPassword membandingkan password dengan hash tersimpan secara constant-time.
func VerifyPassword(password, encodedHash string) (bool, error) {
	// Parse string PHC
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, errors.New("format hash tidak valid")
	}

	var memory, time uint32
	var threads uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	originalHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	// Hitung ulang hash dengan parameter dan salt yang sama
	computedHash := argon2.IDKey(
		[]byte(password),
		salt,
		time,
		memory,
		threads,
		uint32(len(originalHash)),
	)

	// Perbandingan constant-time untuk mencegah timing attack
	return subtle.ConstantTimeCompare(originalHash, computedHash) == 1, nil
}
