// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package plugin

import (
	"context"
	"sync"

	"github.com/kumo-go/kutils/status"
)

var (
	registryMu sync.RWMutex
	registry   []Entity
	stoned     bool
)

// RegistryPlugin registers a plugin.
func RegistryPlugin(entity Entity) status.Status {
	registryMu.Lock()
	defer registryMu.Unlock()

	if stoned {
		panic("plugin registry is sealed")
	}

	if entity == nil {
		return status.InvalidArgumentErrorf("plugin cannot be nil")
	}

	name := entity.Name()
	if name == "" {
		return status.InvalidArgumentErrorf("plugin name cannot be empty")
	}

	for _, item := range registry {
		if item.Name() == name {
			return status.AlreadyExistsErrorf(
				"plugin %q already registered", name,
			)
		}
	}

	registry = append(registry, entity)
	return status.OkStatus()
}

// ListPlugin returns registered plugins in registration order.
func ListPlugin() []Entity {
	registryMu.RLock()
	defer registryMu.RUnlock()

	result := make([]Entity, len(registry))
	copy(result, registry)
	return result
}

// FindPlugin finds a plugin by name.
func FindPlugin(name string) (Entity, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()

	for _, entity := range registry {
		if entity.Name() == name {
			return entity, nil
		}
	}

	return nil, status.NotFoundErrorf("plugin %q not found", name)
}

// sealRegistry seals the registry and returns a snapshot.
func sealRegistry() []Entity {
	registryMu.Lock()
	defer registryMu.Unlock()

	stoned = true

	result := make([]Entity, len(registry))
	copy(result, registry)

	return result
}

// Load loads plugins in registration order.
func Load(ctx context.Context) status.Status {
	plugins := sealRegistry()

	for _, entity := range plugins {
		if err := ctx.Err(); err != nil {
			return status.CancelledErrorf(
				"loading plugins cancelled: %v", err,
			)
		}

		if s := entity.Load(ctx); !s.OK() {
			return s
		}
	}

	return status.OkStatus()
}

// Unload unloads plugins in reverse registration order.
func Unload(ctx context.Context) status.Status {
	plugins := sealRegistry()

	var firstErr status.Status
	failed := false

	for i := len(plugins) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			if !failed {
				firstErr = status.CancelledErrorf(
					"unloading plugins cancelled: %v", err,
				)
				failed = true
			}
			break
		}

		if s := plugins[i].Unload(ctx); !s.OK() {
			if !failed {
				firstErr = s
				failed = true
			}
		}
	}

	if failed {
		return firstErr
	}

	return status.OkStatus()
}
