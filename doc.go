// Copyright © 2026 Yoshiki Shibata. All rights reserved.

package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/YoshikiShibata/tools/util/files"
)

var cmdDoc = &Command{
	UsageLine: "doc [package.]class[.method]",
	Short:     "show Javadoc of a Java class or method",
	Long: `
Doc shows the Javadoc of the specified class or method, which is read from
the Java source files under the directory specified by the PATH_TO_JAVA_SRC
environment variable. For example:

    oak doc Integer.hashCode
    oak doc java.util.List.size
    oak doc String

If the class exists in more than one package, or the method is overloaded,
you are asked to select one of them.
`,
}

func init() {
	cmdDoc.Run = runDoc
}

// docInput is used for reading the user's selections.
var docInput = bufio.NewScanner(os.Stdin)

// classSource is a Java source file of a class.
type classSource struct {
	name string // fully qualified class name
	path string // path of the source file
}

// docEntry is a Javadoc comment with the declaration which follows it.
type docEntry struct {
	signature string
	comment   []string
}

func runDoc(cmd *Command, args []string) {
	if len(args) != 1 {
		cmd.Usage()
	}

	root := os.Getenv("PATH_TO_JAVA_SRC")
	if root == "" {
		exit(fmt.Errorf("PATH_TO_JAVA_SRC is not set"), codeError)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		exit(fmt.Errorf("PATH_TO_JAVA_SRC (%s) is not a directory", root),
			codeError)
	}

	pkg, class, method := parseDocTarget(args[0])
	if class == "" {
		cmd.Usage()
	}

	srcs, err := findClassSources(root, class)
	if err != nil {
		exit(err, codeError)
	}
	if pkg != "" {
		srcs = filterByPackage(srcs, pkg)
	}
	if len(srcs) == 0 {
		exit(fmt.Errorf("class %s is not found", qualify(pkg, class)), codeError)
	}

	names := make([]string, len(srcs))
	for i, src := range srcs {
		names[i] = src.name
	}
	src := srcs[choose("Select a class", names)]

	lines, err := files.ReadAllLines(src.path)
	if err != nil {
		exit(err, codeError)
	}
	entries := findJavadocs(lines, class, method)
	if len(entries) == 0 {
		if method == "" {
			exit(fmt.Errorf("Javadoc of %s is not found", src.name), codeError)
		}
		exit(fmt.Errorf("Javadoc of %s.%s is not found", src.name, method),
			codeError)
	}

	signatures := make([]string, len(entries))
	for i, e := range entries {
		signatures[i] = e.signature
	}
	entry := entries[choose("Select a method", signatures)]

	fmt.Printf("%s\n\n%s\n\n%s\n", src.name, entry.signature,
		formatJavadoc(entry.comment))
}

// parseDocTarget splits the argument of the doc command into a package name,
// a class name and a method name. A method name is assumed to start with
// a lower case letter.
func parseDocTarget(target string) (pkg, class, method string) {
	parts := strings.Split(target, ".")
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if last != "" && unicode.IsLower([]rune(last)[0]) {
			method = last
			parts = parts[:len(parts)-1]
		}
	}
	class = parts[len(parts)-1]
	pkg = strings.Join(parts[:len(parts)-1], ".")
	return pkg, class, method
}

func qualify(pkg, class string) string {
	if pkg == "" {
		return class
	}
	return pkg + "." + class
}

// findClassSources finds all source files of the class under the root
// directory, sorted by their fully qualified class names.
func findClassSources(root, class string) ([]classSource, error) {
	fileName := class + ".java"
	var srcs []classSource
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != fileName {
			return nil
		}
		srcs = append(srcs, classSource{
			name: qualify(findPackage(path), class),
			path: path,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(srcs, func(i, j int) bool {
		if srcs[i].name != srcs[j].name {
			return srcs[i].name < srcs[j].name
		}
		return srcs[i].path < srcs[j].path
	})
	return srcs, nil
}

func filterByPackage(srcs []classSource, pkg string) []classSource {
	var result []classSource
	for _, src := range srcs {
		if strings.HasPrefix(src.name, pkg+".") &&
			!strings.Contains(src.name[len(pkg)+1:], ".") {
			result = append(result, src)
		}
	}
	return result
}

// choose asks the user to select one of items and returns its index.
// If there is only one item, it is selected without asking.
func choose(prompt string, items []string) int {
	if len(items) == 1 {
		return 0
	}

	for i, item := range items {
		fmt.Printf("%3d) %s\n", i+1, item)
	}
	for {
		fmt.Printf("%s [1-%d]: ", prompt, len(items))
		if !docInput.Scan() {
			fmt.Println()
			if err := docInput.Err(); err != nil {
				exit(err, codeError)
			}
			exit(fmt.Errorf("no selection"), codeError)
		}
		n, err := strconv.Atoi(strings.TrimSpace(docInput.Text()))
		if err == nil && 1 <= n && n <= len(items) {
			return n - 1
		}
		fmt.Println("invalid selection")
	}
}

// maxDeclarationLines is the maximum number of lines which are read as
// a declaration following a Javadoc comment.
const maxDeclarationLines = 20

// findJavadocs finds the Javadoc comments of the method in the source lines.
// If method is empty, the Javadoc comment of the class is searched.
func findJavadocs(lines []string, class, method string) []docEntry {
	var re *regexp.Regexp
	if method == "" {
		re = regexp.MustCompile(`\b(class|interface|enum|record)\s+` +
			regexp.QuoteMeta(class) + `\b`)
	} else {
		re = regexp.MustCompile(`(^|[^\w$.])` + regexp.QuoteMeta(method) +
			`\s*\(`)
	}

	var entries []docEntry
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(unescapeUnicode(lines[i]))
		if !strings.HasPrefix(line, "/**") || strings.HasPrefix(line, "/**/") {
			continue
		}

		// collect the Javadoc comment
		start := i
		for !strings.Contains(strings.TrimPrefix(
			strings.TrimSpace(unescapeUnicode(lines[i])), "/**"), "*/") {
			if i+1 == len(lines) {
				return entries
			}
			i++
		}
		comment := make([]string, 0, i-start+1)
		for _, l := range lines[start : i+1] {
			comment = append(comment, unescapeUnicode(l))
		}

		decl, ok := readDeclaration(lines[i+1:])
		if !ok {
			continue
		}
		loc := re.FindStringIndex(decl)
		if loc == nil {
			continue
		}
		if method != "" {
			// exclude a field initialized by calling the method
			if eq := strings.Index(decl, "="); eq >= 0 && eq < loc[1] {
				continue
			}
		}
		entries = append(entries, docEntry{signature: decl, comment: comment})
		if method == "" {
			break
		}
	}
	return entries
}

// readDeclaration reads the declaration from lines and returns it without
// annotations, the body, and redundant spaces.
func readDeclaration(lines []string) (string, bool) {
	var buf strings.Builder
	for i, line := range lines {
		if i == maxDeclarationLines {
			break
		}
		line = strings.TrimSpace(unescapeUnicode(line))
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "/*") {
			// another comment without a declaration
			return "", false
		}
		buf.WriteString(line)
		buf.WriteString(" ")

		decl := stripAnnotations(buf.String())
		if end := strings.IndexAny(decl, "{;="); end >= 0 {
			if decl[end] != '=' {
				decl = decl[:end]
			}
			decl = strings.Join(strings.Fields(decl), " ")
			decl = strings.ReplaceAll(decl, "( ", "(")
			decl = strings.ReplaceAll(decl, " )", ")")
			return decl, true
		}
	}
	return "", false
}

// stripAnnotations removes annotations such as @Override and
// @Deprecated(since="9") from s.
func stripAnnotations(s string) string {
	var buf strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '@' || strings.HasPrefix(s[i+1:], "interface") {
			buf.WriteByte(s[i])
			continue
		}

		// skip the annotation name
		j := i + 1
		for j < len(s) && (s[j] == '.' || s[j] == '_' || s[j] == '$' ||
			unicode.IsLetter(rune(s[j])) || unicode.IsDigit(rune(s[j]))) {
			j++
		}
		// skip the arguments of the annotation
		k := j
		for k < len(s) && s[k] == ' ' {
			k++
		}
		if k < len(s) && s[k] == '(' {
			depth := 0
			for ; k < len(s); k++ {
				if s[k] == '(' {
					depth++
				} else if s[k] == ')' {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if k == len(s) {
				// the arguments continue on the next line
				return buf.String()
			}
			j = k + 1
		}
		i = j - 1
	}
	return buf.String()
}

// formatJavadoc removes "/**", "*/" and the leading "*" of each line from
// the Javadoc comment.
func formatJavadoc(comment []string) string {
	var lines []string
	for i, line := range comment {
		line = strings.TrimLeft(line, " \t")
		if i == 0 {
			line = strings.TrimPrefix(line, "/**")
		}
		if i == len(comment)-1 {
			line = strings.TrimRight(line, " \t")
			line = strings.TrimSuffix(line, "*/")
		}
		if strings.HasPrefix(line, "*") {
			line = line[1:]
		}
		line = strings.TrimPrefix(line, " ")
		lines = append(lines, strings.TrimRight(line, " \t"))
	}

	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}
