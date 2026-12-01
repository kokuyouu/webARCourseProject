package redisstore

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"webar.local/backend/auth/domain"
)

var rotate = redis.NewScript(`
	local current = redis.call("GET", KEYS[1])
	if not current or string.sub(current, 1, 65) ~= ARGV[1] .. "\n" then
		return nil
	end
	local user = string.sub(current, 66)
	redis.call("SET", KEYS[1], ARGV[2] .. "\n" .. user, "EX", ARGV[3])
	return user
`)

var revoke = redis.NewScript(`
	local current = redis.call("GET", KEYS[1])
	if current and string.sub(current, 1, 65) == ARGV[1] .. "\n" then
		redis.call("DEL", KEYS[1])
	end
	return 1
`)

type Sessions struct {
	Redis *redis.Client
	TTL   time.Duration
}

func (s Sessions) Issue(ctx context.Context, user domain.Identity) (string, error) {
	id := randomPart(16)
	raw := id + "." + randomPart(32)
	value := digest(raw) + "\n" + user.ID + "\n" + user.Username
	ok, err := s.Redis.SetNX(ctx, key(id), value, s.TTL).Result()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("refresh session key already exists")
	}
	return raw, nil
}

func (s Sessions) Rotate(ctx context.Context, raw string) (domain.Identity, string, error) {
	id, valid := sessionID(raw)
	if !valid {
		return domain.Identity{}, "", domain.ErrSession
	}
	replacement := id + "." + randomPart(32)
	value, err := rotate.Run(ctx, s.Redis, []string{key(id)}, digest(raw), digest(replacement), int64(s.TTL/time.Second)).Text()
	if errors.Is(err, redis.Nil) {
		return domain.Identity{}, "", domain.ErrSession
	}
	if err != nil {
		return domain.Identity{}, "", err
	}
	userID, username, found := strings.Cut(value, "\n")
	if !found || userID == "" || username == "" {
		return domain.Identity{}, "", errors.New("invalid refresh session record")
	}
	return domain.Identity{ID: userID, Username: username}, replacement, nil
}

func (s Sessions) Revoke(ctx context.Context, raw string) error {
	id, valid := sessionID(raw)
	if !valid {
		return nil
	}
	return revoke.Run(ctx, s.Redis, []string{key(id)}, digest(raw)).Err()
}

func key(id string) string {
	return "auth:refresh:" + id
}

func randomPart(size int) string {
	b := make([]byte, size)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func digest(raw string) string {
	hash := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(hash[:])
}

func sessionID(raw string) (string, bool) {
	if len(raw) != 66 {
		return "", false
	}
	id, secret, ok := strings.Cut(raw, ".")
	if !ok {
		return "", false
	}
	idBytes, idErr := base64.RawURLEncoding.Strict().DecodeString(id)
	secretBytes, secretErr := base64.RawURLEncoding.Strict().DecodeString(secret)
	return id, idErr == nil && secretErr == nil && len(idBytes) == 16 && len(secretBytes) == 32
}
