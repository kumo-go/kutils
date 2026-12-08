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
	"time"

	"github.com/songzhibin97/gkit/cache/local_cache"
)

// memoryCache wraps gkit's local_cache and preserves the behavior used when
// Redis is unavailable.
type memoryCache struct {
	c             local_cache.Cache
	defaultExpire time.Duration
}

// NewMemoryCache creates an in-memory backend. defaultExpire is the default
// expiration time used by SetDefault.
func NewMemoryCache(defaultExpire time.Duration) Cache {
	return &memoryCache{
		c: local_cache.NewCache(
			local_cache.SetDefaultExpire(defaultExpire),
			local_cache.SetCapture(func(string, interface{}) {}), // Disable default stdout logging.
		),
		defaultExpire: defaultExpire,
	}
}

func (m *memoryCache) Get(key string) (any, bool) {
	return m.c.Get(key)
}

func (m *memoryCache) Set(key string, value any, ttl time.Duration) {
	m.c.Set(key, value, ttl)
}

func (m *memoryCache) SetDefault(key string, value any) {
	m.c.SetDefault(key, value)
}

// increment implements the shared increment logic: if the key does not exist,
// it initializes the counter to int64(n) with the specified TTL; otherwise,
// it calls IncrementInt64.
func (m *memoryCache) increment(key string, n int64, ttl time.Duration) (int64, error) {
	if _, ok := m.c.Get(key); !ok {
		m.c.Set(key, n, ttl)
		return n, nil
	}
	return m.c.IncrementInt64(key, n)
}

func (m *memoryCache) Increment(key string, n int64) (int64, error) {
	return m.increment(key, n, m.defaultExpire)
}

func (m *memoryCache) IncrementWithExpire(key string, n int64, ttl time.Duration) (int64, error) {
	return m.increment(key, n, ttl)
}

func (m *memoryCache) Exists(key string) bool {
	_, ok := m.c.Get(key)
	return ok
}

func (m *memoryCache) Delete(key string) {
	m.c.Delete(key)
}
