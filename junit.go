// Copyright © 2026 Yoshiki Shibata. All rights reserved.

package main

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// junitJars are the JUnit libraries embedded into oak, so that oak needs
// neither OAK_HOME nor its source directory at run time.
// Only the jars listed here are embedded: other jars which happen to be
// in tools/junit (untracked files) must not change the built binary.
//
//go:embed tools/junit/junit-4.12.jar
//go:embed tools/junit/java-hamcrest-2.0.0.0.jar
//go:embed tools/junit/junit-platform-console-standalone-1.5.2.jar
var junitJars embed.FS

const junitJarsDir = "tools/junit"

// prepareJUnitJars writes the embedded JUnit jars into the "junit"
// directory under the temporary directory, and returns the class path
// consisting of them. A jar which has already been written with the same
// content is not written again.
func prepareJUnitJars(tempDir string) string {
	entries, err := junitJars.ReadDir(junitJarsDir)
	if err != nil {
		exit(err, codeError)
	}

	dir := tempDir + PS + "junit"
	createDirectory(dir)

	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		data, err := junitJars.ReadFile(junitJarsDir + "/" + entry.Name())
		if err != nil {
			exit(err, codeError)
		}

		path := dir + PS + entry.Name()
		if err := writeFileIfChanged(path, data); err != nil {
			exit(fmt.Errorf("failed to write %s: %v", path, err), codeError)
		}
		paths = append(paths, path)
	}
	return strings.Join(paths, PLS)
}

// writeFileIfChanged writes data to path unless the file already has the
// same content. The file is written into a temporary file first and then
// renamed, so that oak running concurrently never sees a partial file.
func writeFileIfChanged(path string, data []byte) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return nil
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".junit-*.jar")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	// os.CreateTemp creates a file with 0600, but the temporary directory
	// may be shared with other users.
	err = f.Chmod(0644)
	if err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmpName, path)
	}
	if err != nil {
		os.Remove(tmpName)
	}
	return err
}
