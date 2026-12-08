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

package eventutil

import (
	"errors"
	"reflect"
	"testing"
)

func TestTriggerReloadWithoutHandlers(t *testing.T) {
	events := &SystemEvents{}

	if err := events.TriggerReload(); err != nil {
		t.Fatalf("TriggerReload() error = %v, want nil", err)
	}
}

func TestRegisterAndTriggerReloadHandlers(t *testing.T) {
	events := &SystemEvents{}

	var calls []int

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 1)
		return nil
	})

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 2)
		return nil
	})

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 3)
		return nil
	})

	if err := events.TriggerReload(); err != nil {
		t.Fatalf("TriggerReload() error = %v, want nil", err)
	}

	want := []int{1, 2, 3}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("Handler calls = %v, want %v", calls, want)
	}
}

func TestTriggerReloadStopsOnError(t *testing.T) {
	events := &SystemEvents{}
	expectedErr := errors.New("reload failed")

	var calls []int

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 1)
		return nil
	})

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 2)
		return expectedErr
	})

	events.RegisterReloadHandler(func() error {
		calls = append(calls, 3)
		return nil
	})

	err := events.TriggerReload()
	if !errors.Is(err, expectedErr) {
		t.Fatalf("TriggerReload() error = %v, want %v", err, expectedErr)
	}

	want := []int{1, 2}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("Handler calls = %v, want %v", calls, want)
	}
}
