// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package kma_cache

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// Compile-time assertion that redisCache implements Cache.
var _ Cache = (*redisCache)(nil)

// newTestRedis attempts to connect to a local Redis instance.
// Tests are skipped if Redis is unavailable, so they do not block local development or CI.
func newTestRedis(t *testing.T) redis.UniversalClient {
	t.Helper()

	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Skipf("skipping Redis backend tests: Redis is unavailable (%v)", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
	})

	return client
}

func TestRedisCache_RoundTrip(t *testing.T) {
	client := newTestRedis(t)
	c := NewRedisCache(client)

	key := "kma_cache_test:rt"
	c.Delete(key)

	t.Cleanup(func() {
		c.Delete(key)
	})

	c.Set(key, "v", time.Minute)
	v, ok := c.Get(key)
	if !ok || v.(string) != "v" {
		t.Fatalf("expected v, got %v ok=%v", v, ok)
	}
	if !c.Exists(key) {
		t.Fatalf("expected key to exist")
	}

	c.Delete(key)
	if c.Exists(key) {
		t.Fatalf("expected key to be deleted")
	}
}

func TestRedisCache_Increment(t *testing.T) {
	client := newTestRedis(t)
	c := NewRedisCache(client)

	key := "kma_cache_test:cnt"
	c.Delete(key)

	t.Cleanup(func() {
		c.Delete(key)
	})

	n, err := c.IncrementWithExpire(key, 1, time.Minute)
	if err != nil || n != 1 {
		t.Fatalf("expected 1, got %d err=%v", n, err)
	}

	n, err = c.Increment(key, 2)
	if err != nil || n != 3 {
		t.Fatalf("expected 3, got %d err=%v", n, err)
	}
}
