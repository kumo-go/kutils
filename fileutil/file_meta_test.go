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

package fileutil

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"
)

func newFileHeader(t *testing.T, filename, contentType string, content []byte) *multipart.FileHeader {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}

	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("CreatePart() error = %v", err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())

	if err := request.ParseMultipartForm(32 << 20); err != nil {
		t.Fatalf("ParseMultipartForm() error = %v", err)
	}
	t.Cleanup(func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	})

	return request.MultipartForm.File["file"][0]
}

func TestDetectMIMEFromHeader(t *testing.T) {
	header := newFileHeader(t, "file.txt", "application/custom", []byte("hello"))

	if got := DetectMIME(header); got != "application/custom" {
		t.Errorf("DetectMIME() = %q, want %q", got, "application/custom")
	}
}

func TestDetectMIMEFromExtension(t *testing.T) {
	tests := []struct {
		filename string
		want     string
	}{
		{"file.json", "application/json"},
		{"file.xml", "application/xml"},
		{"file.pdf", "application/pdf"},
		{"file.zip", "application/zip"},
		{"file.mp4", "video/mp4"},
		{"file.mp3", "audio/mpeg"},
		{"file.csv", "text/csv"},
		{"file.JSON", "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			header := newFileHeader(t, tt.filename, "", nil)

			if got := DetectMIME(header); got != tt.want {
				t.Errorf("DetectMIME() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDetectMIMEFromContent(t *testing.T) {
	// PNG signature and initial bytes.
	content := []byte{
		0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D,
	}

	header := newFileHeader(t, "file.unknown", "", content)

	if got := DetectMIME(header); got != "image/png" {
		t.Errorf("DetectMIME() = %q, want %q", got, "image/png")
	}
}
