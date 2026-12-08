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
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

// DetectMIME detects the MIME type of an uploaded file.
// It prioritizes the Content-Type header, falls back to the file extension,
// and finally attempts to detect the type by reading the first 512 bytes.
func DetectMIME(header *multipart.FileHeader) string {
	// 1. Use the Content-Type header if available.
	if ct := header.Header.Get("Content-Type"); ct != "" {
		return ct
	}

	// 2. Infer the MIME type from the file extension.
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ct := mimeExt(ext); ct != "" {
		return ct
	}

	// 3. Detect the MIME type by inspecting the first 512 bytes.
	f, err := header.Open()
	if err != nil {
		return "application/octet-stream"
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	return http.DetectContentType(buf[:n])
}

// mimeExt maps common file extensions to MIME types that are not covered
// by net/http's MIME type mappings.
func mimeExt(ext string) string {
	switch ext {
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	case ".csv":
		return "text/csv"
	default:
		return ""
	}
}
