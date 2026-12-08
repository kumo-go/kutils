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
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// redisCache wraps go-redis to share cache semantics across multiple instances.
type redisCache struct {
	client redis.UniversalClient
}

// NewRedisCache creates a Redis-backed cache.
func NewRedisCache(client redis.UniversalClient) Cache {
	return &redisCache{client: client}
}

func (r *redisCache) Get(key string) (any, bool) {
	val, err := r.client.Get(context.Background(), key).Result()
	if err != nil {
		// Treat redis.Nil (key not found) and all other errors as cache misses.
		return nil, false
	}
	return val, true
}

func (r *redisCache) Set(key string, value any, ttl time.Duration) {
	if err := r.client.Set(context.Background(), key, value, ttl).Err(); err != nil {
		zap.L().Warn("kma_cache: redis set failed", zap.String("key", key), zap.Error(err))
	}
}

func (r *redisCache) SetDefault(key string, value any) {
	// No expiration.
	if err := r.client.Set(context.Background(), key, value, 0).Err(); err != nil {
		zap.L().Warn("kma_cache: redis setDefault failed", zap.String("key", key), zap.Error(err))
	}
}

func (r *redisCache) Increment(key string, n int64) (int64, error) {
	return r.client.IncrBy(context.Background(), key, n).Result()
}

func (r *redisCache) IncrementWithExpire(key string, n int64, ttl time.Duration) (int64, error) {
	ctx := context.Background()
	v, err := r.client.IncrBy(ctx, key, n).Result()
	if err != nil {
		return 0, err
	}
	// Set the expiration when the counter is first created (window start).
	if v == n {
		if err := r.client.Expire(ctx, key, ttl).Err(); err != nil {
			return v, err
		}
	}
	return v, nil
}

func (r *redisCache) Exists(key string) bool {
	cnt, err := r.client.Exists(context.Background(), key).Result()
	if err != nil {
		return false
	}
	return cnt > 0
}

func (r *redisCache) Delete(key string) {
	if err := r.client.Del(context.Background(), key).Err(); err != nil {
		zap.L().Warn("kma_cache: redis delete failed", zap.String("key", key), zap.Error(err))
	}
}
