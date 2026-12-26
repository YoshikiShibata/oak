// Copyright © 2016, 2017, 2020 Yoshiki Shibata. All rights reserved.

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/YoshikiShibata/tools/util/files"
)

func getCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		exit(err, 1)
	}
	return cwd
}

func exit(err error, exitCode int) {
	fmt.Printf("%v\n", err)
	if *dFlag {
		panic("Debug Mode")
	} else {
		os.Exit(exitCode)
	}
}

func changeDirectoryTo(path string) {
	dPrintf("change directory to %s\n", path)
	err := os.Chdir(path)
	if err != nil {
		exit(err, 1)
	}
}

func findPackage(javaFile string) string {
	lines, err := files.ReadAllLines(javaFile)
	if err != nil {
		exit(err, 1)
	}

	for _, line := range lines {
		line := unescapeUnicode(line)
		dPrintf("%s: %q\n", javaFile, line)
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package") ||
			strings.HasPrefix(line, "\ufeffpackage") {
			tokens := strings.Split(line, " ")
			tokens = strings.Split(tokens[1], ";")
			return tokens[0]
		}
	}
	return ""
}

func findPackageFromCurrentDirectory() string {
	javaFiles := listJavaFiles(".")
	if len(javaFiles) == 0 {
		exit(fmt.Errorf(".java files are not found"), 1)
	}
	pkg := findPackage(javaFiles[0])
	for _, file := range javaFiles[1:] {
		if pkg != findPackage(file) {
			dPrintf("%q vs %q(%s)\n", pkg, findPackage(file), file)
			exit(fmt.Errorf("multiple packages exist"), 1)
		}
	}
	return pkg
}

func listJavaFiles(dir string) []string {
	javaFiles, err := files.ListFiles(dir, func(file string) bool {
		return strings.HasSuffix(file, ".java")
	})
	if err != nil {
		// Any error results in an empty list
		return nil
	}
	return javaFiles
}

func listJarFiles(dir string) []string {
	jarFiles, err := files.ListFiles(dir, func(file string) bool {
		return strings.HasSuffix(file, ".jar")
	})
	if err != nil {
		// Any error results in an empty list
		return nil
	}
	return jarFiles
}

func listTestFiles(dir string) []string {
	return listFiles(dir, true)
}

func listNonTestFiles(dir string) []string {
	return listFiles(dir, false)
}

func listFiles(dir string, testFile bool) []string {
	javaFiles := listJavaFiles(dir)
	files := make([]string, 0, len(javaFiles))

	for _, file := range javaFiles {
		if isJUnitTestFile(dir, file) == testFile {
			files = append(files, file)
		}
	}
	return files
}

func isJUnitTestFile(dir, file string) bool {
	lines, err := files.ReadAllLines(dir + PS + file)
	if err != nil {
		exit(err, 1)
	}

	junitImported := false
	for _, line := range lines {
		line := unescapeUnicode(line)
		if !junitImported &&
			strings.HasPrefix(line, "import") &&
			strings.Index(line, "org.junit.") > 0 {
			junitImported = true
			continue
		}

		if junitImported &&
			strings.HasPrefix(strings.TrimSpace(line), "@Test") {
			return true
		}
	}
	return false
}

// unescapeUnicode translates Unicode escapes in line into the characters.
//
// The Java Language Specification says:
//
// In addition to the processing implied by the grammar, for each raw
// input character that is a backslash \, input processing must consider
// how many other \ characters contiguously precede it, separating it
// from a non-\ character or the start of the input stream. If this
// number is even, then the \ is eligible to begin a Unicode escape; if
// the number is odd, then the \ is not eligible to begin a Unicode escape.
//
// Only raw backslashes are counted: a backslash produced by a Unicode escape
// neither begins another Unicode escape nor precedes a raw backslash.
func unescapeUnicode(line string) string {
	if !strings.Contains(line, "\\"+"u") {
		return line
	}

	var buf strings.Builder
	backslashes := 0 // the number of raw backslashes contiguously preceding i
	for i := 0; i < len(line); {
		c := line[i]
		if c == '\\' && backslashes%2 == 0 &&
			i+1 < len(line) && line[i+1] == 'u' {
			// skip repeated 'u'
			j := i + 1
			for j < len(line) && line[j] == 'u' {
				j++
			}
			if j+4 > len(line) {
				exit(fmt.Errorf("Illegal Unicode Escape: %q", line[i:]), codeError)
			}
			r, err := strconv.ParseUint(line[j:j+4], 16, 32)
			if err != nil {
				exit(fmt.Errorf("Illegal Unicode Escape: %q", line[i:j+4]),
					codeError)
			}
			buf.WriteRune(rune(r))
			i = j + 4
			backslashes = 0
			continue
		}

		if c == '\\' {
			backslashes++
		} else {
			backslashes = 0
		}
		buf.WriteByte(c)
		i++
	}
	return buf.String()
}
