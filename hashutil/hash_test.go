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

package hashutil

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"
)

func TestBcryptHash(t *testing.T) {
	password := "test-password"

	hash := BcryptHash(password)
	if hash == "" {
		t.Fatal("BcryptHash returned an empty hash")
	}

	if !BcryptCheck(password, hash) {
		t.Fatal("BcryptCheck rejected the correct password")
	}

	if BcryptCheck("wrong-password", hash) {
		t.Fatal("BcryptCheck accepted an incorrect password")
	}
}

func TestBcryptCheckInvalidHash(t *testing.T) {
	if BcryptCheck("password", "invalid-hash") {
		t.Fatal("BcryptCheck accepted an invalid hash")
	}
}

func TestMD5V(t *testing.T) {
	input := []byte("hello")

	sum := md5.Sum(input)
	expected := hex.EncodeToString(sum[:])

	if got := MD5V(input); got != expected {
		t.Fatalf("MD5V() = %q, want %q", got, expected)
	}
}
func TestMD5VWithPrefix(t *testing.T) {
	input := []byte("hello")
	prefix := []byte("prefix")

	sum := md5.Sum(input)
	expected := hex.EncodeToString(append(prefix, sum[:]...))

	got := MD5V(input, prefix...)
	if got != expected {
		t.Fatalf("MD5V() = %q, want %q", got, expected)
	}
}
func newUploadFileHeader(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()

	body := &multipart.Writer{}
	_ = body

	// Build a multipart request containing the test file.
	var buf = new(bytes.Buffer)
	writer := multipart.NewWriter(buf)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	header.Set("Content-Type", "application/octet-stream")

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

	request, err := http.NewRequest(http.MethodPost, "/", buf)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	if err := request.ParseMultipartForm(1 << 20); err != nil {
		t.Fatalf("ParseMultipartForm() error = %v", err)
	}

	file, _, err := request.FormFile("file")
	if err != nil {
		t.Fatalf("FormFile() error = %v", err)
	}
	file.Close()

	return request.MultipartForm.File["file"][0]
}

func TestMD5VFile(t *testing.T) {
	content := []byte("hello file")

	header := newUploadFileHeader(t, "test.txt", content)

	sum := md5.Sum(content)
	expected := hex.EncodeToString(sum[:])

	got, err := MD5VFile(header)
	if err != nil {
		t.Fatalf("MD5VFile() error = %v", err)
	}

	if got != expected {
		t.Fatalf("MD5VFile() = %q, want %q", got, expected)
	}
}
