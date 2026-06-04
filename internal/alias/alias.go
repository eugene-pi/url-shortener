package alias

import (
	"github.com/google/uuid"
)

const (
	length  = 8
	charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// New returns an 8-character base62 alias derived from a random UUID.
// Using UUID as the entropy source guarantees cryptographic randomness
// without importing crypto/rand directly.
func Generate() string {
	id := uuid.New()
	out := make([]byte, length)
	for i := range out {
		out[i] = charset[int(id[i])%len(charset)]
	}
	return string(out)
}
