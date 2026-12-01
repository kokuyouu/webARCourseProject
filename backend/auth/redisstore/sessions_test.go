package redisstore

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"webar.local/backend/auth/domain"
)

func TestRefreshRotationAndRevocation(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is required for the Redis integration test")
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal("invalid TEST_REDIS_URL")
	}
	client := redis.NewClient(options)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store := Sessions{Redis: client, TTL: 30 * time.Minute}
	user := domain.Identity{ID: "user-a", Username: "player"}
	raw, err := store.Issue(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	id, valid := sessionID(raw)
	if !valid {
		t.Fatal("issued token is malformed")
	}
	defer client.Del(ctx, key(id))
	value, err := client.Get(ctx, key(id)).Result()
	if err != nil || value != digest(raw)+"\nuser-a\nplayer" {
		t.Fatal("Redis should store the token digest and identity")
	}
	ttl, err := client.TTL(ctx, key(id)).Result()
	if err != nil || ttl < store.TTL-5*time.Second || ttl > store.TTL {
		t.Fatalf("unexpected Redis TTL: %v", ttl)
	}
	if err := client.Expire(ctx, key(id), time.Minute).Err(); err != nil {
		t.Fatal(err)
	}

	type result struct {
		identity domain.Identity
		next     string
		err      error
	}
	outcomes := make(chan result, 2)
	for range 2 {
		go func() {
			identity, next, err := store.Rotate(ctx, raw)
			outcomes <- result{identity, next, err}
		}()
	}
	var next string
	for range 2 {
		got := <-outcomes
		if got.err == nil {
			if got.identity != user || got.next == raw || next != "" {
				t.Fatal("rotation must preserve identity and issue exactly one replacement")
			}
			next = got.next
		} else if !errors.Is(got.err, domain.ErrSession) {
			t.Fatal(got.err)
		}
	}
	if next == "" {
		t.Fatal("both refresh attempts failed")
	}
	ttl, err = client.TTL(ctx, key(id)).Result()
	if err != nil || ttl < store.TTL-5*time.Second || ttl > store.TTL {
		t.Fatalf("unexpected Redis TTL after rotation: %v", ttl)
	}
	if err := store.Revoke(ctx, next); err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Rotate(ctx, next)
	if !errors.Is(err, domain.ErrSession) {
		t.Fatalf("refresh after logout: %v", err)
	}
}
