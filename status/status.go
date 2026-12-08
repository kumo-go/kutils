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
	"fmt"
	"runtime"
	"strings"
)

// StatusCode represents a canonical error code.
// The values are aligned with google.rpc.Code.
type StatusCode int8

const (
	// StatusCodeOK indicates that the operation completed successfully.
	StatusCodeOK StatusCode = iota

	// StatusCodeCancelled indicates that the operation was cancelled.
	StatusCodeCancelled

	// StatusCodeUnknown indicates an unknown error.
	StatusCodeUnknown

	// StatusCodeInvalidArgument indicates that the client specified an invalid argument.
	StatusCodeInvalidArgument

	// StatusCodeDeadlineExceeded indicates that the deadline expired before the operation completed.
	StatusCodeDeadlineExceeded

	// StatusCodeNotFound indicates that the requested resource was not found.
	StatusCodeNotFound

	// StatusCodeAlreadyExists indicates that the resource already exists.
	StatusCodeAlreadyExists

	// StatusCodePermissionDenied indicates that the caller does not have permission to perform the operation.
	StatusCodePermissionDenied

	// StatusCodeResourceExhausted indicates that a resource has been exhausted.
	StatusCodeResourceExhausted

	// StatusCodeFailedPrecondition indicates that the operation was rejected because the system is not in a required state.
	StatusCodeFailedPrecondition

	// StatusCodeAborted indicates that the operation was aborted, typically due to a concurrency issue.
	StatusCodeAborted

	// StatusCodeOutOfRange indicates that the operation was attempted beyond the valid range.
	StatusCodeOutOfRange

	// StatusCodeUnimplemented indicates that the operation is not implemented or supported.
	StatusCodeUnimplemented

	// StatusCodeInternal indicates an internal server error.
	StatusCodeInternal

	// StatusCodeUnavailable indicates that the service is currently unavailable.
	StatusCodeUnavailable

	// StatusCodeDataLoss indicates unrecoverable data loss or corruption.
	StatusCodeDataLoss

	// StatusCodeUnauthenticated indicates that the request does not have valid authentication credentials.
	StatusCodeUnauthenticated

	// StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead is reserved for future expansion and must not be used.
	StatusCodeDoNotUseReservedForFutureExpansionUseDefaultInSwitchInstead StatusCode = 20
)

// StatusCodeToString returns the string representation of a status code.
// It returns an empty string for unknown status codes.
func StatusCodeToString(code StatusCode) string {
	switch code {
	case StatusCodeOK:
		return "OK"
	case StatusCodeCancelled:
		return "CANCELLED"
	case StatusCodeUnknown:
		return "UNKNOWN"
	case StatusCodeInvalidArgument:
		return "INVALID_ARGUMENT"
	case StatusCodeDeadlineExceeded:
		return "DEADLINE_EXCEEDED"
	case StatusCodeNotFound:
		return "NOT_FOUND"
	case StatusCodeAlreadyExists:
		return "ALREADY_EXISTS"
	case StatusCodePermissionDenied:
		return "PERMISSION_DENIED"
	case StatusCodeResourceExhausted:
		return "RESOURCE_EXHAUSTED"
	case StatusCodeFailedPrecondition:
		return "FAILED_PRECONDITION"
	case StatusCodeAborted:
		return "ABORTED"
	case StatusCodeOutOfRange:
		return "OUT_OF_RANGE"
	case StatusCodeUnimplemented:
		return "UNIMPLEMENTED"
	case StatusCodeInternal:
		return "INTERNAL"
	case StatusCodeUnavailable:
		return "UNAVAILABLE"
	case StatusCodeDataLoss:
		return "DATA_LOSS"
	case StatusCodeUnauthenticated:
		return "UNAUTHENTICATED"
	default:
		return ""
	}
}

// SubStatusType identifies the namespace of a sub-status code.
type SubStatusType uint8

const (
	// SubStatusErrno identifies an operating system error code.
	SubStatusErrno SubStatusType = 0

	// SubStatusSignal identifies a signal code.
	SubStatusSignal SubStatusType = 1

	// SubStatusUser identifies a user-defined error code.
	SubStatusUser SubStatusType = 2
)

// String returns the string representation of a sub-status type.
func (s SubStatusType) String() string {
	return fmt.Sprintf("s%d", s)
}

// SourceLocation represents the source location where a status was created.
type SourceLocation struct {
	File     string
	Line     int
	Function string
}

// CallerSourceLocation captures the caller's source location.
func CallerSourceLocation(skip int) SourceLocation {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return SourceLocation{}
	}

	function := ""
	if fn := runtime.FuncForPC(pc); fn != nil {
		function = fn.Name()
	}

	return SourceLocation{
		File:     file,
		Line:     line,
		Function: function,
	}
}

// StatusToStringMode controls which additional information is included in a status string.
type StatusToStringMode uint32

const (
	// StatusToStringNoExtraData excludes additional status information.
	StatusToStringNoExtraData StatusToStringMode = 0

	// StatusToStringWithPayload includes payload information.
	StatusToStringWithPayload StatusToStringMode = 1 << 0

	// StatusToStringWithSourceLocation includes source locations.
	StatusToStringWithSourceLocation StatusToStringMode = 1 << 1

	// StatusToStringWithEverything includes all additional status information.
	StatusToStringWithEverything StatusToStringMode = ^StatusToStringMode(0)

	// StatusToStringDefault is the default string representation mode.
	StatusToStringDefault StatusToStringMode = StatusToStringWithPayload
)

// Status represents an error status with optional contextual information.
type Status struct {
	code    StatusCode
	subType SubStatusType
	subCode int32
	message string

	payloads        map[string][]byte
	sourceLocations []SourceLocation
}

// NewStatus creates a status with the specified code and message.
func NewStatus(code StatusCode, message string) *Status {
	return &Status{
		code:    code,
		message: message,
	}
}

// OK reports whether the status represents success.
func (s *Status) OK() bool {
	return s == nil || s.code == StatusCodeOK
}

// Code returns the canonical status code.
func (s *Status) Code() StatusCode {
	if s == nil {
		return StatusCodeOK
	}
	return s.code
}

// SubType returns the sub-status type.
func (s *Status) SubType() SubStatusType {
	if s == nil {
		return SubStatusErrno
	}
	return s.subType
}

// SubCode returns the sub-status code.
func (s *Status) SubCode() int32 {
	if s == nil {
		return 0
	}
	return s.subCode
}

// Message returns the status message.
func (s *Status) Message() string {
	if s == nil {
		return ""
	}
	return s.message
}

// Error implements the error interface.
func (s *Status) Error() string {
	return s.ToString(StatusToStringDefault)
}

// ToString returns the formatted status string.
func (s *Status) ToString(mode StatusToStringMode) string {
	if s == nil {
		return "OK(s0:0)"
	}

	var b strings.Builder

	code := StatusCodeToString(s.code)
	if code == "" {
		code = "UNKNOWN"
	}

	fmt.Fprintf(&b, "%s(%s:%d)", code, s.subType, s.subCode)

	if s.message != "" {
		b.WriteString(": ")
		b.WriteString(s.message)
	}

	if mode&StatusToStringWithSourceLocation != 0 {
		for _, loc := range s.sourceLocations {
			fmt.Fprintf(&b, "\n  at %s (%s:%d)", loc.Function, loc.File, loc.Line)
		}
	}

	return b.String()
}

// AddSourceLocation adds the caller's source location to the status.
func (s *Status) AddSourceLocation(skip int) {
	if s == nil || s.OK() || s.message == "" {
		return
	}

	loc := CallerSourceLocation(skip + 1)
	if loc.File != "" {
		s.sourceLocations = append(s.sourceLocations, loc)
	}
}

// WithSourceLocation adds the caller's source location and returns the status.
func (s *Status) WithSourceLocation(skip int) *Status {
	s.AddSourceLocation(skip + 1)
	return s
}

// SourceLocations returns a copy of the recorded source locations.
func (s *Status) SourceLocations() []SourceLocation {
	if s == nil {
		return nil
	}

	return append([]SourceLocation(nil), s.sourceLocations...)
}

// OkStatus returns an OK status.
func OkStatus() *Status {
	return &Status{}
}

// CancelledErrorf returns a CANCELLED status.
func CancelledErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeCancelled, fmt.Sprintf(format, args...))
}

// UnknownErrorf returns an UNKNOWN status.
func UnknownErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeUnknown, fmt.Sprintf(format, args...))
}

// InvalidArgumentErrorf returns an INVALID_ARGUMENT status.
func InvalidArgumentErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeInvalidArgument, fmt.Sprintf(format, args...))
}

// DeadlineExceededErrorf returns a DEADLINE_EXCEEDED status.
func DeadlineExceededErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeDeadlineExceeded, fmt.Sprintf(format, args...))
}

// NotFoundErrorf returns a NOT_FOUND status.
func NotFoundErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeNotFound, fmt.Sprintf(format, args...))
}

// AlreadyExistsErrorf returns an ALREADY_EXISTS status.
func AlreadyExistsErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeAlreadyExists, fmt.Sprintf(format, args...))
}

// PermissionDeniedErrorf returns a PERMISSION_DENIED status.
func PermissionDeniedErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodePermissionDenied, fmt.Sprintf(format, args...))
}

// ResourceExhaustedErrorf returns a RESOURCE_EXHAUSTED status.
func ResourceExhaustedErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeResourceExhausted, fmt.Sprintf(format, args...))
}

// FailedPreconditionErrorf returns a FAILED_PRECONDITION status.
func FailedPreconditionErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeFailedPrecondition, fmt.Sprintf(format, args...))
}

// AbortedErrorf returns an ABORTED status.
func AbortedErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeAborted, fmt.Sprintf(format, args...))
}

// OutOfRangeErrorf returns an OUT_OF_RANGE status.
func OutOfRangeErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeOutOfRange, fmt.Sprintf(format, args...))
}

// UnimplementedErrorf returns an UNIMPLEMENTED status.
func UnimplementedErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeUnimplemented, fmt.Sprintf(format, args...))
}

// InternalErrorf returns an INTERNAL status.
func InternalErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeInternal, fmt.Sprintf(format, args...))
}

// UnavailableErrorf returns an UNAVAILABLE status.
func UnavailableErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeUnavailable, fmt.Sprintf(format, args...))
}

// DataLossErrorf returns a DATA_LOSS status.
func DataLossErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeDataLoss, fmt.Sprintf(format, args...))
}

// UnauthenticatedErrorf returns an UNAUTHENTICATED status.
func UnauthenticatedErrorf(format string, args ...any) *Status {
	return NewStatus(StatusCodeUnauthenticated, fmt.Sprintf(format, args...))
}
