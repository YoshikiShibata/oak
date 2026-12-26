/*
 * Test data for oak doc.
 */
package p.a;

/**
 * Foo in p.a.
 */
public class Foo {
    /**
     * The value computed by bar.
     */
    private final int value = bar();

    /**
     * The maximum value.
     */
    @Native public static final int MAX = 10;

    /**
     * Twice the maximum value.
     */
    public static final int TWICE = 2 * MAX;

    /**
     * The separator.
     */
    public static final String SEP = ";";

    /**
     * Returns zero.
     *
     * @return zero
     */
    @Override
    public int bar() {
        return 0;
    }

    /**
     * Returns the given value.
     *
     * <pre>
     *     int x = foo.bar(1);
     * </pre>
     *
     * @param x a value
     * @return x
     */
    @Deprecated(since = "1",
                forRemoval = true)
    public int bar(
            int x) {
        return x;
    }

    /** Does nothing. */
    @SuppressWarnings({"unchecked", "rawtypes"}) public void baz() {
    }

    // no Javadoc
    public void qux() {
    }

    private int helper(int n) {
        if (n > 0) { // }
            return n;
        }
        char c = '{'; /* { */
        return "}".length();
    }

    static final Runnable R = new Runnable() {
        public void run() {
        }
    };

    static class Inner {
        public int bar() {
            return 1;
        }
    }
}
