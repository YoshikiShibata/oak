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
	UsageLine: "doc [package.]class[.member]",
	Short:     "show Javadoc of a Java class, method or field",
	Long: `
Doc shows the Javadoc of the specified class, method, field or enum constant,
which is read from
the Java source files under the directory specified by the PATH_TO_JAVA_SRC
environment variable. For example:

    oak doc Integer.hashCode
    oak doc Integer.MAX_VALUE
    oak doc java.util.List.size
    oak doc String

If the class exists in more than one package, or more than one member has
the name (such as overloaded methods), you are asked to select one of them.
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

	class, member, srcs, err := resolveDocTarget(root, args[0])
	if err != nil {
		exit(err, codeError)
	}
	if class == "" {
		cmd.Usage()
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
	entries := findJavadocs(lines, class, member)
	if len(entries) == 0 {
		if member == "" {
			exit(fmt.Errorf("Javadoc of %s is not found", src.name), codeError)
		}
		exit(fmt.Errorf("Javadoc of %s.%s is not found", src.name, member),
			codeError)
	}

	signatures := make([]string, len(entries))
	for i, e := range entries {
		signatures[i] = e.signature
	}
	entry := entries[choose("Select a member", signatures)]

	fmt.Printf("%s\n\n%s\n\n%s\n", src.name, entry.signature,
		formatJavadoc(entry.comment))
}

// resolveDocTarget resolves the argument of the doc command into a class
// name, a member name and the source files of the class. If the last element
// of the argument starts with an upper case letter, it is a class name such as
// java.net.URL, or a member name such as Integer.MAX_VALUE: it is tried as a
// class name first, and then as a member name.
func resolveDocTarget(root, target string) (class, member string, srcs []classSource, err error) {
	pkg, class, member := parseDocTarget(target)
	srcs, err = findClassSourcesInPackage(root, pkg, class)
	if err != nil || len(srcs) > 0 {
		return class, member, srcs, err
	}

	if member == "" && pkg != "" {
		parts := strings.Split(pkg, ".")
		altClass := parts[len(parts)-1]
		altPkg := strings.Join(parts[:len(parts)-1], ".")
		altSrcs, err := findClassSourcesInPackage(root, altPkg, altClass)
		if err != nil {
			return "", "", nil, err
		}
		if len(altSrcs) > 0 {
			return altClass, class, altSrcs, nil
		}
	}
	return "", "", nil, fmt.Errorf("class %s is not found", qualify(pkg, class))
}

// parseDocTarget splits the argument of the doc command into a package name,
// a class name and a member name. Only a member name starting with a lower
// case letter is recognized as a member name.
func parseDocTarget(target string) (pkg, class, member string) {
	parts := strings.Split(target, ".")
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if last != "" && unicode.IsLower([]rune(last)[0]) {
			member = last
			parts = parts[:len(parts)-1]
		}
	}
	class = parts[len(parts)-1]
	pkg = strings.Join(parts[:len(parts)-1], ".")
	return pkg, class, member
}

// findClassSourcesInPackage finds the source files of the class in the
// package. If pkg is empty, the class in any package is found.
func findClassSourcesInPackage(root, pkg, class string) ([]classSource, error) {
	if class == "" {
		return nil, nil
	}
	srcs, err := findClassSources(root, class)
	if err != nil {
		return nil, err
	}
	if pkg != "" {
		srcs = filterByPackage(srcs, pkg)
	}
	return srcs, nil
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

// findJavadocs finds the Javadoc comments of the member (a method, a field
// or an enum constant) in the source lines. If member is empty, the Javadoc
// comment of the class is searched.
func findJavadocs(lines []string, class, member string) []docEntry {
	var classRe, callRe, fieldRe *regexp.Regexp
	if member == "" {
		classRe = regexp.MustCompile(`\b(class|interface|enum|record)\s+` +
			regexp.QuoteMeta(class) + `\b`)
	} else {
		name := `(^|[^\w$.])` + regexp.QuoteMeta(member)
		callRe = regexp.MustCompile(name + `\s*\(`)
		fieldRe = regexp.MustCompile(name + `\s*(=|,|$)`)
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
		if member == "" {
			if classRe.MatchString(decl) {
				entries = append(entries, docEntry{signature: decl, comment: comment})
				break
			}
			continue
		}
		if isMemberDeclaration(decl, callRe, fieldRe) {
			entries = append(entries, docEntry{signature: decl, comment: comment})
		}
	}
	return entries
}

// isMemberDeclaration reports whether decl declares the member: a method or
// an enum constant with arguments matched by callRe, or a field or an enum
// constant without arguments matched by fieldRe.
func isMemberDeclaration(decl string, callRe, fieldRe *regexp.Regexp) bool {
	eq := strings.Index(decl, "=")
	// exclude a field initialized by calling the method
	if loc := callRe.FindStringIndex(decl); loc != nil {
		if eq < 0 || eq > loc[1] {
			return true
		}
	}
	// exclude a parameter of a method, and a field initialized with the field
	if loc := fieldRe.FindStringIndex(decl); loc != nil {
		p := strings.Index(decl, "(")
		if (p < 0 || p > loc[0]) && (eq < 0 || eq > loc[0]) {
			return true
		}
	}
	return false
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

		decl := strings.TrimSpace(stripAnnotations(buf.String()))
		end := indexOutsideLiterals(decl, "{;")
		if end < 0 && strings.HasSuffix(decl, ",") && isBalanced(decl) {
			// an enum constant followed by other constants
			end = len(decl) - 1
		}
		if end >= 0 {
			decl = strings.Join(strings.Fields(decl[:end]), " ")
			decl = strings.ReplaceAll(decl, "( ", "(")
			decl = strings.ReplaceAll(decl, " )", ")")
			decl = strings.TrimSpace(strings.TrimSuffix(decl, "="))
			return decl, true
		}
	}
	return "", false
}

// indexOutsideLiterals returns the index of the first byte of s which is one
// of chars and is not in a string or character literal, or -1.
func indexOutsideLiterals(s, chars string) int {
	var quote byte // the quote of the current literal, or 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quote != 0 && c == '\\':
			i++ // skip the escaped character
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case strings.IndexByte(chars, c) >= 0:
			return i
		}
	}
	return -1
}

// isBalanced reports whether parentheses and angle brackets outside literals
// are balanced in s, so that a trailing comma doesn't separate parameters
// or type parameters.
func isBalanced(s string) bool {
	parens, angles := 0, 0
	for i := 0; i < len(s); {
		j := indexOutsideLiterals(s[i:], "()<>")
		if j < 0 {
			break
		}
		i += j
		switch s[i] {
		case '(':
			parens++
		case ')':
			parens--
		case '<':
			angles++
		case '>':
			if i == 0 || s[i-1] != '-' { // not a lambda arrow
				angles--
			}
		}
		i++
	}
	return parens == 0 && angles == 0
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
