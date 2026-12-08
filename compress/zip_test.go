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

package compress

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestZipAndUnzip(t *testing.T) {
	tempDir := t.TempDir()

	sourceDir := filepath.Join(tempDir, "source")
	nestedDir := filepath.Join(sourceDir, "nested")

	if err := os.MkdirAll(nestedDir, 0755); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		"hello.txt":       "Hello, world!",
		"nested/data.txt": "Nested file content.",
	}

	for name, content := range files {
		path := filepath.Join(sourceDir, filepath.FromSlash(name))
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test ZIP compression.
	zipFile := filepath.Join(tempDir, "archive.zip")
	paths, err := Zip(zipFile, sourceDir)
	if err != nil {
		t.Fatalf("Zip() error = %v", err)
	}

	if len(paths) != 4 {
		t.Fatalf("Zip() returned %d paths, want 4: %v", len(paths), paths)
	}

	// Test ZIP extraction.
	destDir := filepath.Join(tempDir, "extracted")
	extractedPaths, err := Unzip(zipFile, destDir)
	if err != nil {
		t.Fatalf("Unzip() error = %v", err)
	}

	if len(extractedPaths) != len(paths) {
		t.Fatalf("Unzip() returned %d paths, want %d", len(extractedPaths), len(paths))
	}

	// Verify extracted file contents.
	for name, want := range files {
		path := filepath.Join(destDir, "source", filepath.FromSlash(name))

		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", path, err)
		}

		if string(got) != want {
			t.Errorf("File %q = %q, want %q", name, got, want)
		}
	}

	// Verify archive entry paths.
	sort.Strings(paths)
	sort.Strings(extractedPaths)

	if !reflect.DeepEqual(paths, extractedPaths) {
		t.Errorf("Extracted paths = %v, want %v", extractedPaths, paths)
	}
}
