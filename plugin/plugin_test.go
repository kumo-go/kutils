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
	"reflect"
	"strings"
	"testing"

	"github.com/kumo-go/kutils/status"
)

type testPlugin struct {
	name         string
	routerPath   string
	dependencies []string
	loadFunc     func(context.Context) status.Status
	unloadFunc   func(context.Context) status.Status
}

func (p *testPlugin) Name() string {
	return p.name
}

func (p *testPlugin) RouterPath() string {
	return p.routerPath
}

func (p *testPlugin) Dependencies() []string {
	return p.dependencies
}

func (p *testPlugin) Load(ctx context.Context) status.Status {
	if p.loadFunc != nil {
		return p.loadFunc(ctx)
	}
	return status.OkStatus()
}

func (p *testPlugin) Unload(ctx context.Context) status.Status {
	if p.unloadFunc != nil {
		return p.unloadFunc(ctx)
	}
	return status.OkStatus()
}

// resetRegistry resets the global registry before each test.
func resetRegistry(t *testing.T) {
	t.Helper()

	registryMu.Lock()
	registry = nil
	stoned = false
	registryMu.Unlock()

	t.Cleanup(func() {
		registryMu.Lock()
		registry = nil
		stoned = false
		registryMu.Unlock()
	})
}

func newTestPlugin(name string) *testPlugin {
	return &testPlugin{
		name:       name,
		routerPath: "/" + name,
	}
}

func requireOK(t *testing.T, s status.Status) {
	t.Helper()

	if !s.OK() {
		t.Fatalf("expected OK status, got: %s", s.Error())
	}
}

func requireNotOK(t *testing.T, s status.Status) {
	t.Helper()

	if s.OK() {
		t.Fatal("expected non-OK status")
	}
}

func requireOrder(t *testing.T, got, want []string) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected order: got %v, want %v", got, want)
	}
}

func TestRegistryPlugin(t *testing.T) {
	resetRegistry(t)

	a := newTestPlugin("a")
	b := newTestPlugin("b")

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))

	plugins := ListPlugin()
	if len(plugins) != 2 {
		t.Fatalf("unexpected plugin count: got %d, want 2", len(plugins))
	}

	if plugins[0].Name() != "a" || plugins[1].Name() != "b" {
		t.Fatalf("unexpected registration order: %q, %q",
			plugins[0].Name(), plugins[1].Name())
	}
}

func TestRegistryPluginNil(t *testing.T) {
	resetRegistry(t)

	s := RegistryPlugin(nil)
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "plugin cannot be nil") {
		t.Fatalf("unexpected error: %s", s.Error())
	}
}

func TestRegistryPluginEmptyName(t *testing.T) {
	resetRegistry(t)

	s := RegistryPlugin(newTestPlugin(""))
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "plugin name cannot be empty") {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	if got := len(ListPlugin()); got != 0 {
		t.Fatalf("unexpected plugin count: got %d, want 0", got)
	}
}

func TestRegistryPluginDuplicate(t *testing.T) {
	resetRegistry(t)

	requireOK(t, RegistryPlugin(newTestPlugin("a")))

	s := RegistryPlugin(newTestPlugin("a"))
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), `plugin "a" already registered`) {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	if got := len(ListPlugin()); got != 1 {
		t.Fatalf("unexpected plugin count: got %d, want 1", got)
	}
}

func TestListPluginReturnsCopy(t *testing.T) {
	resetRegistry(t)

	requireOK(t, RegistryPlugin(newTestPlugin("a")))

	plugins := ListPlugin()
	plugins[0] = newTestPlugin("changed")

	got := ListPlugin()
	if got[0].Name() != "a" {
		t.Fatalf("registry was modified through returned slice: got %q", got[0].Name())
	}
}

func TestFindPlugin(t *testing.T) {
	resetRegistry(t)

	a := newTestPlugin("a")
	requireOK(t, RegistryPlugin(a))

	got, err := FindPlugin("a")
	if err != nil {
		t.Fatalf("FindPlugin returned unexpected error: %v", err)
	}

	if got != a {
		t.Fatal("FindPlugin returned a different plugin")
	}
}

func TestFindPluginNotFound(t *testing.T) {
	resetRegistry(t)

	_, err := FindPlugin("missing")
	if err == nil {
		t.Fatal("expected an error for missing plugin")
	}

	if !strings.Contains(err.Error(), `plugin "missing" not found`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSealRegistry(t *testing.T) {
	resetRegistry(t)

	requireOK(t, RegistryPlugin(newTestPlugin("a")))

	plugins := sealRegistry()

	if len(plugins) != 1 || plugins[0].Name() != "a" {
		t.Fatalf("unexpected registry snapshot: %v", plugins)
	}

	registryMu.RLock()
	sealed := stoned
	registryMu.RUnlock()

	if !sealed {
		t.Fatal("expected registry to be sealed")
	}

	// Sealing again should still return the registered plugins.
	plugins = sealRegistry()
	if len(plugins) != 1 || plugins[0].Name() != "a" {
		t.Fatalf("unexpected registry snapshot after second seal: %v", plugins)
	}
}

func TestRegistryPluginAfterSealPanics(t *testing.T) {
	resetRegistry(t)

	sealRegistry()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic when registering after registry is sealed")
		}
	}()

	RegistryPlugin(newTestPlugin("a"))
}

func TestLoadOrder(t *testing.T) {
	resetRegistry(t)

	var calls []string

	for _, name := range []string{"a", "b", "c"} {
		name := name
		p := newTestPlugin(name)
		p.loadFunc = func(context.Context) status.Status {
			calls = append(calls, name)
			return status.OkStatus()
		}

		requireOK(t, RegistryPlugin(p))
	}

	requireOK(t, Load(context.Background()))
	requireOrder(t, calls, []string{"a", "b", "c"})
}

func TestLoadStopsOnError(t *testing.T) {
	resetRegistry(t)

	var calls []string

	a := newTestPlugin("a")
	a.loadFunc = func(context.Context) status.Status {
		calls = append(calls, "a")
		return status.OkStatus()
	}

	b := newTestPlugin("b")
	b.loadFunc = func(context.Context) status.Status {
		calls = append(calls, "b")
		return status.InternalErrorf("load b failed")
	}

	c := newTestPlugin("c")
	c.loadFunc = func(context.Context) status.Status {
		calls = append(calls, "c")
		return status.OkStatus()
	}

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))
	requireOK(t, RegistryPlugin(c))

	s := Load(context.Background())
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "load b failed") {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	requireOrder(t, calls, []string{"a", "b"})
}

func TestLoadCancelled(t *testing.T) {
	resetRegistry(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls []string

	a := newTestPlugin("a")
	a.loadFunc = func(context.Context) status.Status {
		calls = append(calls, "a")
		cancel()
		return status.OkStatus()
	}

	b := newTestPlugin("b")
	b.loadFunc = func(context.Context) status.Status {
		calls = append(calls, "b")
		return status.OkStatus()
	}

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))

	s := Load(ctx)
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "loading plugins cancelled") {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	requireOrder(t, calls, []string{"a"})
}

func TestLoadCancelledBeforeStart(t *testing.T) {
	resetRegistry(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var called bool

	p := newTestPlugin("a")
	p.loadFunc = func(context.Context) status.Status {
		called = true
		return status.OkStatus()
	}

	requireOK(t, RegistryPlugin(p))

	s := Load(ctx)
	requireNotOK(t, s)

	if called {
		t.Fatal("plugin Load should not be called after context cancellation")
	}
}

func TestUnloadReverseOrder(t *testing.T) {
	resetRegistry(t)

	var calls []string

	for _, name := range []string{"a", "b", "c"} {
		name := name
		p := newTestPlugin(name)
		p.unloadFunc = func(context.Context) status.Status {
			calls = append(calls, name)
			return status.OkStatus()
		}

		requireOK(t, RegistryPlugin(p))
	}

	requireOK(t, Unload(context.Background()))
	requireOrder(t, calls, []string{"c", "b", "a"})
}

func TestUnloadContinuesOnError(t *testing.T) {
	resetRegistry(t)

	var calls []string

	a := newTestPlugin("a")
	a.unloadFunc = func(context.Context) status.Status {
		calls = append(calls, "a")
		return status.OkStatus()
	}

	b := newTestPlugin("b")
	b.unloadFunc = func(context.Context) status.Status {
		calls = append(calls, "b")
		return status.InternalErrorf("unload b failed")
	}

	c := newTestPlugin("c")
	c.unloadFunc = func(context.Context) status.Status {
		calls = append(calls, "c")
		return status.OkStatus()
	}

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))
	requireOK(t, RegistryPlugin(c))

	s := Unload(context.Background())
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "unload b failed") {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	// Unload continues after an error and preserves reverse order.
	requireOrder(t, calls, []string{"c", "b", "a"})
}

func TestUnloadReturnsFirstError(t *testing.T) {
	resetRegistry(t)

	a := newTestPlugin("a")
	a.unloadFunc = func(context.Context) status.Status {
		return status.InternalErrorf("first error")
	}

	b := newTestPlugin("b")
	b.unloadFunc = func(context.Context) status.Status {
		return status.InternalErrorf("second error")
	}

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))

	s := Unload(context.Background())
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "second error") {
		t.Fatalf("expected first error in unload order, got: %s", s.Error())
	}
}

func TestUnloadCancelled(t *testing.T) {
	resetRegistry(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls []string

	a := newTestPlugin("a")
	a.unloadFunc = func(context.Context) status.Status {
		calls = append(calls, "a")
		return status.OkStatus()
	}

	b := newTestPlugin("b")
	b.unloadFunc = func(context.Context) status.Status {
		calls = append(calls, "b")
		cancel()
		return status.OkStatus()
	}

	requireOK(t, RegistryPlugin(a))
	requireOK(t, RegistryPlugin(b))

	s := Unload(ctx)
	requireNotOK(t, s)

	if !strings.Contains(s.Error(), "unloading plugins cancelled") {
		t.Fatalf("unexpected error: %s", s.Error())
	}

	// Cancellation is observed before the next plugin is unloaded.
	requireOrder(t, calls, []string{"b"})
}

func TestLoadSealsRegistry(t *testing.T) {
	resetRegistry(t)

	requireOK(t, RegistryPlugin(newTestPlugin("a")))
	requireOK(t, Load(context.Background()))

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic after Load sealed the registry")
		}
	}()

	RegistryPlugin(newTestPlugin("b"))
}

func TestUnloadSealsRegistry(t *testing.T) {
	resetRegistry(t)

	requireOK(t, RegistryPlugin(newTestPlugin("a")))
	requireOK(t, Unload(context.Background()))

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic after Unload sealed the registry")
		}
	}()

	RegistryPlugin(newTestPlugin("b"))
}
