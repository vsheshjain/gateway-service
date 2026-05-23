package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

type SeedItem struct {
	ProfileID string
	RawKey    string
	Status    string
}

func DefaultSeed() []SeedItem {
	return []SeedItem{
		{
			ProfileID: "profile001",
			RawKey:    "sk_live_demo_key_1",
			Status:    "active",
		},
		{
			ProfileID: "profile002",
			RawKey:    "sk_live_demo_key_2",
			Status:    "active",
		},
		{
			ProfileID: "profile003",
			RawKey:    "sk_live_demo_key_3",
			Status:    "active",
		},
	}
}

func ToSeedModels(items []SeedItem) []Model {
	out := make([]Model, 0, len(items))
	for _, item := range items {
		hash := sha256.Sum256([]byte(item.RawKey))
		keyHash := hex.EncodeToString(hash[:])
		prefix := item.RawKey
		if len(prefix) > 16 {
			prefix = prefix[:16]
		}
		out = append(out, Model{
			ProfileID: strings.TrimSpace(item.ProfileID),
			KeyHash:   keyHash,
			KeyPrefix: prefix,
			Status:    strings.ToLower(strings.TrimSpace(item.Status)),
		})
	}
	return out
}
