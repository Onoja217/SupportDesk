package identity

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

// NewID returns a cryptographically random, UUID-shaped identifier.
func NewID() (domain.ID, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate random identifier: %w", err)
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(value[:])
	return domain.ID(encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]), nil
}
