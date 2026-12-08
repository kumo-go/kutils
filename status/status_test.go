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

package status

import (
	"errors"
	"strings"
	"testing"
)

func TestStatusCodeToString(t *testing.T) {
	tests := []struct {
		code StatusCode
		want string
	}{
		{StatusCodeOK, "OK"},
		{StatusCodeCancelled, "CANCELLED"},
		{StatusCodeUnknown, "UNKNOWN"},
		{StatusCodeInvalidArgument, "INVALID_ARGUMENT"},
		{StatusCodeDeadlineExceeded, "DEADLINE_EXCEEDED"},
		{StatusCodeNotFound, "NOT_FOUND"},
		{StatusCodeAlreadyExists, "ALREADY_EXISTS"},
		{StatusCodePermissionDenied, "PERMISSION_DENIED"},
		{StatusCodeResourceExhausted, "RESOURCE_EXHAUSTED"},
		{StatusCodeFailedPrecondition, "FAILED_PRECONDITION"},
		{StatusCodeAborted, "ABORTED"},
		{StatusCodeOutOfRange, "OUT_OF_RANGE"},
		{StatusCodeUnimplemented, "UNIMPLEMENTED"},
		{StatusCodeInternal, "INTERNAL"},
		{StatusCodeUnavailable, "UNAVAILABLE"},
		{StatusCodeDataLoss, "DATA_LOSS"},
		{StatusCodeUnauthenticated, "UNAUTHENTICATED"},
		{StatusCode(99), ""},
		{StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead, ""},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := StatusCodeToString(tt.code); got != tt.want {
				t.Errorf("StatusCodeToString(%d) = %q, want %q",
					tt.code, got, tt.want)
			}
		})
	}
}

func TestSubStatusTypeString(t *testing.T) {
	tests := []struct {
		subType SubStatusType
		want    string
	}{
		{SubStatusErrno, "s0"},
		{SubStatusSignal, "s1"},
		{SubStatusUser, "s2"},
		{SubStatusType(3), "s3"},
	}

	for _, tt := range tests {
		if got := tt.subType.String(); got != tt.want {
			t.Errorf("SubStatusType(%d).String() = %q, want %q",
				tt.subType, got, tt.want)
		}
	}
}

func TestNewStatus(t *testing.T) {
	st := NewStatus(StatusCodeNotFound, "resource not found")

	if st.Code() != StatusCodeNotFound {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeNotFound)
	}

	if st.Message() != "resource not found" {
		t.Errorf("Message() = %q, want %q", st.Message(), "resource not found")
	}

	if st.OK() {
		t.Error("OK() = true, want false")
	}

	if st.SubType() != SubStatusErrno {
		t.Errorf("SubType() = %v, want %v", st.SubType(), SubStatusErrno)
	}

	if st.SubCode() != 0 {
		t.Errorf("SubCode() = %d, want 0", st.SubCode())
	}
}

func TestOkStatus(t *testing.T) {
	st := OkStatus()

	if !st.OK() {
		t.Error("OK() = false, want true")
	}

	if st.Code() != StatusCodeOK {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeOK)
	}

	if st.Message() != "" {
		t.Errorf("Message() = %q, want empty string", st.Message())
	}
}

func TestStatusError(t *testing.T) {
	st := NewStatus(StatusCodeNotFound, "resource not found")

	var err error = st

	if !errors.Is(err, st) {
		t.Error("errors.Is(err, st) = false, want true")
	}

	if got, want := err.Error(), "NOT_FOUND(s0:0): resource not found"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestStatusToString(t *testing.T) {
	tests := []struct {
		name string
		st   *Status
		mode StatusToStringMode
		want string
	}{
		{
			name: "OK status",
			st:   OkStatus(),
			mode: StatusToStringNoExtraData,
			want: "OK(s0:0)",
		},
		{
			name: "error without message",
			st:   NewStatus(StatusCodeInternal, ""),
			mode: StatusToStringNoExtraData,
			want: "INTERNAL(s0:0)",
		},
		{
			name: "error with message",
			st:   NewStatus(StatusCodeNotFound, "user not found"),
			mode: StatusToStringNoExtraData,
			want: "NOT_FOUND(s0:0): user not found",
		},
		{
			name: "unknown status code",
			st:   NewStatus(StatusCode(99), "unknown"),
			mode: StatusToStringNoExtraData,
			want: "UNKNOWN(s0:0): unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.st.ToString(tt.mode); got != tt.want {
				t.Errorf("ToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusToStringWithSourceLocation(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")
	st.sourceLocations = []SourceLocation{
		{
			File:     "status_test.go",
			Line:     100,
			Function: "TestStatusToStringWithSourceLocation",
		},
	}

	got := st.ToString(StatusToStringWithSourceLocation)

	if !strings.Contains(got, "internal error") {
		t.Errorf("ToString() does not contain the message: %q", got)
	}

	if !strings.Contains(got, "status_test.go:100") {
		t.Errorf("ToString() does not contain the source location: %q", got)
	}
}

func TestCallerSourceLocation(t *testing.T) {
	loc := CallerSourceLocation(0)

	if loc.File == "" {
		t.Fatal("CallerSourceLocation() returned an empty file")
	}

	if loc.Line <= 0 {
		t.Errorf("Line = %d, want positive line number", loc.Line)
	}

	if !strings.Contains(loc.Function, "TestCallerSourceLocation") {
		t.Errorf("Function = %q, want TestCallerSourceLocation", loc.Function)
	}
}

func TestAddSourceLocation(t *testing.T) {
	t.Run("error with message", func(t *testing.T) {
		st := NewStatus(StatusCodeInternal, "internal error")
		st.AddSourceLocation(0)

		if len(st.SourceLocations()) != 1 {
			t.Fatalf("SourceLocations() length = %d, want 1",
				len(st.SourceLocations()))
		}

		loc := st.SourceLocations()[0]
		if loc.File == "" || loc.Line <= 0 {
			t.Errorf("invalid source location: %+v", loc)
		}
	})

	t.Run("OK status", func(t *testing.T) {
		st := OkStatus()
		st.AddSourceLocation(0)

		if len(st.SourceLocations()) != 0 {
			t.Error("OK status should not record source locations")
		}
	})

	t.Run("error without message", func(t *testing.T) {
		st := NewStatus(StatusCodeInternal, "")
		st.AddSourceLocation(0)

		if len(st.SourceLocations()) != 0 {
			t.Error("status without message should not record source locations")
		}
	})
}

func TestWithSourceLocation(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")

	got := st.WithSourceLocation(0)

	if got != st {
		t.Error("WithSourceLocation() should return the original status")
	}

	if len(st.SourceLocations()) != 1 {
		t.Errorf("SourceLocations() length = %d, want 1",
			len(st.SourceLocations()))
	}
}

func TestSourceLocationsReturnsCopy(t *testing.T) {
	st := NewStatus(StatusCodeInternal, "internal error")
	st.sourceLocations = []SourceLocation{
		{File: "original.go", Line: 10},
	}

	locations := st.SourceLocations()
	locations[0].File = "modified.go"

	if got := st.SourceLocations()[0].File; got != "original.go" {
		t.Errorf("SourceLocations() exposed internal data: got %q", got)
	}
}

func TestErrorFactories(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string, ...any) *Status
		code StatusCode
	}{
		{"Cancelled", CancelledErrorf, StatusCodeCancelled},
		{"Unknown", UnknownErrorf, StatusCodeUnknown},
		{"InvalidArgument", InvalidArgumentErrorf, StatusCodeInvalidArgument},
		{"DeadlineExceeded", DeadlineExceededErrorf, StatusCodeDeadlineExceeded},
		{"NotFound", NotFoundErrorf, StatusCodeNotFound},
		{"AlreadyExists", AlreadyExistsErrorf, StatusCodeAlreadyExists},
		{"PermissionDenied", PermissionDeniedErrorf, StatusCodePermissionDenied},
		{"ResourceExhausted", ResourceExhaustedErrorf, StatusCodeResourceExhausted},
		{"FailedPrecondition", FailedPreconditionErrorf, StatusCodeFailedPrecondition},
		{"Aborted", AbortedErrorf, StatusCodeAborted},
		{"OutOfRange", OutOfRangeErrorf, StatusCodeOutOfRange},
		{"Unimplemented", UnimplementedErrorf, StatusCodeUnimplemented},
		{"Internal", InternalErrorf, StatusCodeInternal},
		{"Unavailable", UnavailableErrorf, StatusCodeUnavailable},
		{"DataLoss", DataLossErrorf, StatusCodeDataLoss},
		{"Unauthenticated", UnauthenticatedErrorf, StatusCodeUnauthenticated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.fn("request %d failed", 42)

			if st == nil {
				t.Fatal("factory returned nil")
			}

			if st.Code() != tt.code {
				t.Errorf("Code() = %v, want %v", st.Code(), tt.code)
			}

			if got, want := st.Message(), "request 42 failed"; got != want {
				t.Errorf("Message() = %q, want %q", got, want)
			}

			if st.OK() {
				t.Error("OK() = true, want false")
			}
		})
	}
}

func TestNilStatus(t *testing.T) {
	var st *Status

	if !st.OK() {
		t.Error("nil Status should be OK")
	}

	if st.Code() != StatusCodeOK {
		t.Errorf("Code() = %v, want %v", st.Code(), StatusCodeOK)
	}

	if st.Message() != "" {
		t.Errorf("Message() = %q, want empty string", st.Message())
	}

	if st.Error() != "OK(s0:0)" {
		t.Errorf("Error() = %q, want %q", st.Error(), "OK(s0:0)")
	}

	if st.SourceLocations() != nil {
		t.Error("SourceLocations() = non-nil, want nil")
	}

	st.AddSourceLocation(0)
	if st.WithSourceLocation(0) != nil {
		t.Error("WithSourceLocation() on nil receiver should return nil")
	}
}
