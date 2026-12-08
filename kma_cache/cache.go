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

import "time"

// Cache defines a generic cache abstraction. It uses Redis as the backend
// when Redis is available, and an in-memory backend otherwise.
//
// This interface is a fixed contract shared across plans. Do not rename it
// or change its method signatures.
type Cache interface {
	Get(key string) (any, bool)
	Set(key string, value any, ttl time.Duration)
	SetDefault(key string, value any)
	Increment(key string, n int64) (int64, error)
	IncrementWithExpire(key string, n int64, ttl time.Duration) (int64, error)
	Exists(key string) bool
	Delete(key string)
}
