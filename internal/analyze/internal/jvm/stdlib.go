package jvm

import "strings"

// jdkPrefixes are the package prefixes the JDK ships, written with their
// trailing dot so that a prefix matches the packages below it and never a
// longer name beside it ("javax." must not match "javassist").
//
// The javax packages are listed one by one rather than taken as a whole
// prefix: the same prefix carries libraries that never shipped with the
// platform -- javax.servlet, javax.persistence, javax.inject -- and coupling
// to those is coupling to a third party.
var jdkPrefixes = []string{
	"java.",
	"jdk.",
	"javax.accessibility.",
	"javax.annotation.processing.",
	"javax.crypto.",
	"javax.imageio.",
	"javax.lang.model.",
	"javax.management.",
	"javax.naming.",
	"javax.net.",
	"javax.print.",
	"javax.rmi.ssl.",
	"javax.script.",
	"javax.security.auth.",
	"javax.security.cert.",
	"javax.security.sasl.",
	"javax.smartcardio.",
	"javax.sound.",
	"javax.sql.",
	"javax.swing.",
	"javax.tools.",
	"javax.transaction.xa.",
	"javax.xml.",
}

// IsJDK reports whether a qualified path names a package the JDK ships, which
// is what the JVM languages call their standard library. A path that equals a
// prefix counts, as it does in IsInternal.
func IsJDK(path string) bool {
	for _, prefix := range jdkPrefixes {
		if strings.HasPrefix(path, prefix) || path+"." == prefix {
			return true
		}
	}
	return false
}

// javaLang is the package every Java file imports by default.
const javaLang = "java.lang"

// javaLangTypes are the public types of java.lang, which a Java file names
// without an import. Kotlin imports the same package by default.
var javaLangTypes = []string{
	"AbstractMethodError", "Appendable", "ArithmeticException", "ArrayIndexOutOfBoundsException",
	"ArrayStoreException", "AssertionError", "AutoCloseable", "Boolean", "Byte", "CharSequence",
	"Character", "Class", "ClassCastException", "ClassLoader", "ClassNotFoundException",
	"CloneNotSupportedException", "Cloneable", "Comparable", "Deprecated", "Double", "Enum",
	"Error", "Exception", "Float", "FunctionalInterface", "IllegalAccessException",
	"IllegalArgumentException", "IllegalStateException", "IndexOutOfBoundsException",
	"InstantiationException", "Integer", "InterruptedException", "Iterable", "LinkageError",
	"Long", "Math", "NegativeArraySizeException", "NoSuchFieldException", "NoSuchMethodException",
	"NullPointerException", "Number", "NumberFormatException", "Object", "OutOfMemoryError",
	"Override", "Process", "ProcessBuilder", "Record", "ReflectiveOperationException", "Runnable",
	"Runtime", "RuntimeException", "SafeVarargs", "SecurityException", "Short",
	"StackOverflowError", "StrictMath", "String", "StringBuffer", "StringBuilder",
	"StringIndexOutOfBoundsException", "SuppressWarnings", "System", "Thread", "ThreadLocal",
	"Throwable", "UnsupportedOperationException", "Void", "VirtualMachineError",
}

// JavaLangDefaults returns the default imports of a Java file: every
// java.lang type, by simple name.
func JavaLangDefaults() map[string]string {
	out := make(map[string]string, len(javaLangTypes))
	for _, name := range javaLangTypes {
		out[name] = javaLang
	}
	return out
}
