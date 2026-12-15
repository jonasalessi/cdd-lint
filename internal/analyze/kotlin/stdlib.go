package kotlin

import (
	"strings"

	"github.com/jonasalessi/cdd-lint/internal/analyze/internal/jvm"
)

// stdlibPrefix is the package tree the language's own standard library
// occupies. The trailing dot is what keeps the kotlinx tree out: coroutines
// and serialization ship and version apart from the language, so coupling to
// them is coupling to a library.
const stdlibPrefix = "kotlin."

// isStdlib reports whether a qualified path names a standard-library
// package. A Kotlin file stands on two platforms at once: the language's own
// library and the JDK it runs on.
func isStdlib(path string) bool {
	return strings.HasPrefix(path, stdlibPrefix) || jvm.IsJDK(path)
}

// defaultImports are the types the default imports of a Kotlin/JVM file
// bring in, by package.
var defaultImports = map[string][]string{
	"kotlin": {"Any", "Array", "Boolean", "BooleanArray", "Byte", "ByteArray", "Char", "CharArray",
		"CharSequence", "Comparable", "Comparator", "Deprecated", "Double", "DoubleArray", "Enum", "Error",
		"Exception", "Float", "FloatArray", "Function", "IllegalArgumentException", "IllegalStateException",
		"IndexOutOfBoundsException", "Int", "IntArray", "Lazy", "Long", "LongArray", "NoSuchElementException",
		"Nothing", "NullPointerException", "Number", "NumberFormatException", "Pair", "Result",
		"RuntimeException", "Short", "ShortArray", "String", "Suppress", "Throwable", "Triple", "Unit",
		"UnsupportedOperationException"},
	"kotlin.collections": {"ArrayList", "Collection", "HashMap", "HashSet", "Iterable", "Iterator",
		"LinkedHashMap", "LinkedHashSet", "List", "Map", "MutableCollection", "MutableIterable",
		"MutableList", "MutableMap", "MutableSet", "Set"},
	"kotlin.ranges":    {"CharRange", "IntRange", "LongRange"},
	"kotlin.sequences": {"Sequence"},
	"kotlin.text":      {"Regex", "StringBuilder"},
	"kotlin.jvm":       {"JvmField", "JvmName", "JvmOverloads", "JvmStatic", "Throws"},
}

// defaultTypes returns every type a Kotlin file names without an import:
// the Kotlin default imports first, then java.lang for the names they leave.
func defaultTypes() map[string]string {
	out := jvm.JavaLangDefaults()
	for pkg, names := range defaultImports {
		for _, name := range names {
			out[name] = pkg
		}
	}
	return out
}
