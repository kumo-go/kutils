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

package stacktrace

import (
	"regexp"
	"strconv"
	"strings"
)

// Frame represents the result of parsing a stack frame.
type Frame struct {
	File string
	Line int
	Func string
}

var fileLineRe = regexp.MustCompile(`\s*(.+\.go):(\d+)\s*$`)

// FindFinalCaller parses the file and line number of the final business caller
// from zap's entry.Stack text.
//
// It scans frames from top to bottom, selecting the first project code frame
// while filtering out third-party libraries, standard libraries, and framework middleware.
func FindFinalCaller(stack string) (Frame, bool) {
	if stack == "" {
		return Frame{}, false
	}
	lines := strings.Split(stack, "\n")
	var currFunc string
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if m := fileLineRe.FindStringSubmatch(line); m != nil {
			file := m[1]
			ln, _ := strconv.Atoi(m[2])
			if shouldSkip(file) {
				// Skip this frame and reset the function name to avoid mismatching frames.
				currFunc = ""
				continue
			}
			return Frame{File: file, Line: ln, Func: currFunc}, true
		}
		// Record the function name; the next line usually contains the file and line number.
		currFunc = line
	}
	return Frame{}, false
}

func shouldSkip(file string) bool {
	// Third-party libraries and the Go module cache.
	if strings.Contains(file, "/go/pkg/mod/") {
		return true
	}
	if strings.Contains(file, "/go.uber.org/") {
		return true
	}
	if strings.Contains(file, "/gorm.io/") {
		return true
	}
	// Standard library.
	if strings.Contains(file, "/go/go") && strings.Contains(file, "/src/") { // e.g. /Users/name/go/go1.24.2/src/net/http/server.go
		return true
	}
	// Framework paths that should not be treated as the final caller.
	if strings.Contains(file, "/server/core/zap.go") {
		return true
	}
	if strings.Contains(file, "/server/core/") {
		return true
	}
	if strings.Contains(file, "/server/utils/errorhook/") {
		return true
	}
	if strings.Contains(file, "/server/middleware/") {
		return true
	}
	if strings.Contains(file, "/server/router/") {
		return true
	}
	return false
}
