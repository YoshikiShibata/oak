// Copyright © 2026 Yoshiki Shibata. All rights reserved.

package main

import (
	"bufio"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/YoshikiShibata/tools/util/files"
)

const testJavaSrc = "tests/doc/javasrc"

func TestParseDocTarget(t *testing.T) {
	for _, test := range []struct {
		target, pkg, class, method string
	}{
		{"Integer", "", "Integer", ""},
		{"Integer.hashCode", "", "Integer", "hashCode"},
		{"java.lang.Integer", "java.lang", "Integer", ""},
		{"java.lang.Integer.hashCode", "java.lang", "Integer", "hashCode"},
	} {
		pkg, class, method := parseDocTarget(test.target)
		if pkg != test.pkg || class != test.class || method != test.method {
			t.Errorf("parseDocTarget(%q) = %q, %q, %q, want %q, %q, %q",
				test.target, pkg, class, method,
				test.pkg, test.class, test.method)
		}
	}
}

func TestFindClassSources(t *testing.T) {
	srcs, err := findClassSources(testJavaSrc, "Foo")
	if err != nil {
		t.Fatal(err)
	}
	want := []classSource{
		{"p.a.Foo", filepath.Join(testJavaSrc, "m1/p/a/Foo.java")},
		{"p.b.Foo", filepath.Join(testJavaSrc, "m2/p/b/Foo.java")},
	}
	if !reflect.DeepEqual(srcs, want) {
		t.Errorf("findClassSources() = %v, want %v", srcs, want)
	}

	got := filterByPackage(srcs, "p.b")
	if !reflect.DeepEqual(got, want[1:]) {
		t.Errorf("filterByPackage(p.b) = %v, want %v", got, want[1:])
	}
	if got := filterByPackage(srcs, "p"); len(got) != 0 {
		t.Errorf("filterByPackage(p) = %v, want none", got)
	}
}

func TestFindJavadocs(t *testing.T) {
	lines, err := files.ReadAllLines(filepath.Join(testJavaSrc, "m1/p/a/Foo.java"))
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		method string
		want   []string // signatures
	}{
		{"", []string{"public class Foo"}},
		{"bar", []string{"public int bar()", "public int bar(int x)"}},
		{"baz", []string{"public void baz()"}},
		{"qux", nil},
		{"value", []string{"private final int value = bar()"}},
		{"MAX", []string{"public static final int MAX = 10"}},
		{"SEP", []string{`public static final String SEP = ";"`}},
		{"TWICE", []string{"public static final int TWICE = 2 * MAX"}},
		{"x", nil},
	} {
		var got []string
		for _, e := range findJavadocs(lines, "Foo", test.method) {
			got = append(got, e.signature)
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("findJavadocs(%q) = %q, want %q", test.method, got, test.want)
		}
	}
}

func TestFindJavadocsOfEnum(t *testing.T) {
	lines, err := files.ReadAllLines(filepath.Join(testJavaSrc, "m1/p/a/Color.java"))
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		member string
		want   []string // signatures
	}{
		{"", []string{"public enum Color"}},
		{"RED", []string{"RED(1)"}},
		{"GREEN", []string{"GREEN"}},
		{"BLUE", []string{"BLUE"}},
	} {
		var got []string
		for _, e := range findJavadocs(lines, "Color", test.member) {
			got = append(got, e.signature)
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("findJavadocs(%q) = %q, want %q", test.member, got, test.want)
		}
	}
}

func TestResolveDocTarget(t *testing.T) {
	for _, test := range []struct {
		target, class, member string
		names                 []string // class names of the sources
	}{
		{"p.a.Foo", "Foo", "", []string{"p.a.Foo"}},
		{"p.a.Foo.bar", "Foo", "bar", []string{"p.a.Foo"}},
		{"p.a.Foo.MAX", "Foo", "MAX", []string{"p.a.Foo"}},
		{"Foo.NOPE", "Foo", "NOPE", []string{"p.a.Foo", "p.b.Foo"}},
		{"Color.RED", "Color", "RED", []string{"p.a.Color"}},
	} {
		class, member, srcs, err := resolveDocTarget(testJavaSrc, test.target)
		if err != nil {
			t.Errorf("resolveDocTarget(%q) failed: %v", test.target, err)
			continue
		}
		var names []string
		for _, src := range srcs {
			names = append(names, src.name)
		}
		if class != test.class || member != test.member ||
			!reflect.DeepEqual(names, test.names) {
			t.Errorf("resolveDocTarget(%q) = %q, %q, %q, want %q, %q, %q",
				test.target, class, member, names,
				test.class, test.member, test.names)
		}
	}

	for _, target := range []string{"p.c.Foo", "Bar", "Bar.MAX", "p.Foo.MAX"} {
		if _, _, _, err := resolveDocTarget(testJavaSrc, target); err == nil {
			t.Errorf("resolveDocTarget(%q) succeeded, want an error", target)
		}
	}
}

func TestFormatJavadoc(t *testing.T) {
	for _, test := range []struct {
		comment []string
		want    string
	}{
		{[]string{"    /** Does nothing. */"}, "Does nothing."},
		{
			[]string{
				"    /**",
				"     * Returns x.",
				"     *",
				"     * <pre>",
				"     *     return x;",
				"     * </pre>",
				"     */",
			},
			"Returns x.\n\n<pre>\n    return x;\n</pre>",
		},
	} {
		if got := formatJavadoc(test.comment); got != test.want {
			t.Errorf("formatJavadoc(%q) = %q, want %q", test.comment, got, test.want)
		}
	}
}

func TestChoose(t *testing.T) {
	saved := docInput
	defer func() { docInput = saved }()

	stdout := os.Stdout
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	os.Stdout = devNull
	defer func() { os.Stdout = stdout }()

	docInput = bufio.NewScanner(strings.NewReader("x\n0\n3\n2\n"))
	if got := choose("Select", []string{"a", "b", "c"}); got != 2 {
		t.Errorf("choose() = %d, want 2", got)
	}
	if got := choose("Select", []string{"a", "b"}); got != 1 {
		t.Errorf("choose() = %d, want 1", got)
	}
	if got := choose("Select", []string{"a"}); got != 0 {
		t.Errorf("choose() = %d, want 0", got)
	}
}
