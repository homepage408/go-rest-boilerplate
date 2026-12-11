package helper

import (
	"fmt"
	"os"
	"strconv"
)

func ParseIntEnv(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("'%s' (%q) bukan angka valid: %w", key, v, err)
	}
	return n, nil
}

func RequireEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("'%s' wajib diisi", key)
	}
	return v, nil
}
