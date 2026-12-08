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

package compress

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Zip compresses the specified source paths into a ZIP archive.
//
// Directories are traversed recursively, preserving their relative paths.
// It returns the paths of the entries added to the archive.
//
// Returned paths always use forward slashes and do not have a trailing slash.
func Zip(zipFile string, sourcePaths ...string) ([]string, error) {
	outFile, err := os.Create(zipFile)
	if err != nil {
		return nil, err
	}

	zipWriter := zip.NewWriter(outFile)
	var paths []string

	for _, sourcePath := range sourcePaths {
		info, err := os.Stat(sourcePath)
		if err != nil {
			return nil, closeZipWriter(zipWriter, outFile, err)
		}

		baseDir := filepath.Dir(sourcePath)

		err = filepath.Walk(sourcePath, func(filePath string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}

			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("unsupported symbolic link: %s", filePath)
			}

			relPath, err := filepath.Rel(baseDir, filePath)
			if err != nil {
				return err
			}

			archivePath := filepath.ToSlash(relPath)

			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}

			header.Name = archivePath

			if info.IsDir() {
				header.Name += "/"
			} else {
				header.Method = zip.Deflate
			}

			writer, err := zipWriter.CreateHeader(header)
			if err != nil {
				return err
			}

			if !info.IsDir() {
				file, err := os.Open(filePath)
				if err != nil {
					return err
				}

				_, copyErr := io.Copy(writer, file)
				closeErr := file.Close()

				if copyErr != nil {
					return copyErr
				}
				if closeErr != nil {
					return closeErr
				}
			}

			paths = append(paths, archivePath)
			return nil
		})

		if err != nil {
			return nil, closeZipWriter(zipWriter, outFile, err)
		}

		_ = info
	}

	if err := zipWriter.Close(); err != nil {
		outFile.Close()
		return nil, err
	}

	if err := outFile.Close(); err != nil {
		return nil, err
	}

	return paths, nil
}

// Unzip extracts all files from the specified ZIP archive into destDir.
//
// It returns the paths of the extracted archive entries, relative to the
// archive root. Returned paths always use forward slashes and do not have
// a trailing slash.
func Unzip(zipFile string, destDir string) ([]string, error) {
	zipReader, err := zip.OpenReader(zipFile)
	if err != nil {
		return nil, err
	}
	defer zipReader.Close()

	destRoot, err := filepath.Abs(destDir)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(destRoot, os.ModePerm); err != nil {
		return nil, err
	}

	var paths []string

	for _, file := range zipReader.File {
		archivePath, err := cleanArchivePath(file.Name)
		if err != nil {
			return nil, err
		}

		targetPath := filepath.Join(destRoot, filepath.FromSlash(archivePath))

		relPath, err := filepath.Rel(destRoot, targetPath)
		if err != nil {
			return nil, err
		}

		if relPath == ".." ||
			strings.HasPrefix(relPath, ".."+string(filepath.Separator)) ||
			filepath.IsAbs(relPath) {
			return nil, fmt.Errorf("archive entry escapes destination directory: %s", file.Name)
		}

		if file.FileInfo().Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("unsupported symbolic link: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, os.ModePerm); err != nil {
				return nil, err
			}
		} else {
			if err := os.MkdirAll(filepath.Dir(targetPath), os.ModePerm); err != nil {
				return nil, err
			}

			if err := extractFile(file, targetPath); err != nil {
				return nil, err
			}
		}

		paths = append(paths, archivePath)
	}

	return paths, nil
}

// cleanArchivePath validates and normalizes a ZIP entry path.
func cleanArchivePath(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty archive entry name")
	}

	// ZIP paths must use forward slashes. Reject backslashes to prevent
	// platform-dependent path traversal.
	if strings.Contains(name, "\\") {
		return "", fmt.Errorf("invalid archive entry path: %s", name)
	}

	if strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("absolute archive entry path is not allowed: %s", name)
	}

	// Remove the trailing slash used to identify directory entries.
	name = strings.TrimSuffix(name, "/")

	if name == "" {
		return "", fmt.Errorf("invalid archive entry path")
	}

	cleanName := path.Clean(name)

	if cleanName == "." || cleanName == ".." ||
		strings.HasPrefix(cleanName, "../") ||
		path.IsAbs(cleanName) {
		return "", fmt.Errorf("invalid archive entry path: %s", name)
	}

	// Reject Windows drive-letter paths on all operating systems.
	if len(cleanName) >= 2 &&
		((cleanName[0] >= 'a' && cleanName[0] <= 'z') ||
			(cleanName[0] >= 'A' && cleanName[0] <= 'Z')) &&
		cleanName[1] == ':' {
		return "", fmt.Errorf("invalid archive entry path: %s", name)
	}

	return cleanName, nil
}

// extractFile extracts a single ZIP entry to the specified destination.
func extractFile(file *zip.File, targetPath string) error {
	inFile, err := file.Open()
	if err != nil {
		return err
	}

	outFile, err := os.OpenFile(
		targetPath,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		file.Mode().Perm(),
	)
	if err != nil {
		inFile.Close()
		return err
	}

	_, copyErr := io.Copy(outFile, inFile)
	outCloseErr := outFile.Close()
	inCloseErr := inFile.Close()

	if copyErr != nil {
		return copyErr
	}
	if outCloseErr != nil {
		return outCloseErr
	}
	if inCloseErr != nil {
		return inCloseErr
	}

	return nil
}

// closeZipWriter closes the ZIP writer and output file, preserving the
// original error when one has already occurred.
func closeZipWriter(writer *zip.Writer, file *os.File, originalErr error) error {
	writerErr := writer.Close()
	fileErr := file.Close()

	if originalErr != nil {
		return originalErr
	}
	if writerErr != nil {
		return writerErr
	}
	return fileErr
}
