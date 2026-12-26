#!/bin/bash

# Copyright (C) 2026 Yoshiki Shibata. All rights reserved.

export PATH_TO_JAVA_SRC="$PWD/javasrc"
OAK="$OAK_HOME/bin/oak"

# expect runs oak doc with the input and checks that the output contains
# the expected text. The target may be preceded by options such as -src.
expect() {
    local input="$1" target="$2" want="$3"
    local out
    out=$(printf "$input" | "$OAK" doc $target)
    if [ $? != 0 ]
    then
        echo "$out"
        echo "oak doc $target failed"
        exit 1
    fi
    echo "$out"
    if ! grep -qF -- "$want" <<< "$out"
    then
        echo "oak doc $target: $want is not found"
        exit 1
    fi
}

# select p.a.Foo and then the second overload
expect '1\n2\n' Foo.bar '@param x a value'
expect '1\n2\n' Foo.bar 'public int bar(int x)'
# select p.b.Foo after an invalid selection
expect '9\n2\n' Foo.bar 'Returns one.'
# no selection is needed with a package name
expect '' p.a.Foo.baz 'Does nothing.'
expect '' p.b.Foo 'Foo in p.b.'
# fields and enum constants
expect '' p.a.Foo.MAX 'public static final int MAX = 10'
expect '' p.a.Foo.SEP 'The separator.'
expect '' Color.GREEN 'Green color.'

# -src shows the source lines as they are
expect '' '-src p.a.Foo.helper' 'return "}".length();'
expect '' '-src p.a.Foo.helper' 'p.a.Foo (m1/p/a/Foo.java:'
expect '1\n2\n' '-src Foo.bar' '            int x) {'
expect '' '-src p.a.Foo.qux' '    public void qux() {'
expect '' '-src p.a.Foo' 'package p.a;'
expect '' '-src Color.BLUE' '    BLUE;'
out=$(printf '1\n' | "$OAK" doc -src Foo.bar)
if grep -qF 'return 1;' <<< "$out"
then
    echo "$out"
    echo "oak doc -src Foo.bar: Inner.bar must not be listed"
    exit 1
fi

# errors
for args in '-src p.a.Foo.nothing' '-bad p.a.Foo'
do
    if "$OAK" doc $args < /dev/null
    then
        echo "oak doc $args must fail"
        exit 1
    fi
done
for target in p.a.Foo.qux p.a.Foo.nothing p.a.Foo.NOPE Bar.bar Bar.MAX p.c.Foo
do
    if "$OAK" doc "$target" < /dev/null
    then
        echo "oak doc $target must fail"
        exit 1
    fi
done
if PATH_TO_JAVA_SRC= "$OAK" doc p.a.Foo < /dev/null
then
    echo "oak doc without PATH_TO_JAVA_SRC must fail"
    exit 1
fi
exit 0
