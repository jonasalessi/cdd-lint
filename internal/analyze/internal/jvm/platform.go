package jvm

// Platform is what a JVM language adds to the shared resolution: the
// project prefixes, its standard-library predicate, and the types its
// default imports bring in without an import statement.
type Platform struct {
	Prefixes []string
	IsStdlib func(path string) bool
	// Defaults maps a simple name to the package a default import brings
	// it from, e.g. String to java.lang.
	Defaults map[string]string
}

// IsInternal reports whether a qualified path belongs to the project: it does
// when it equals one of the prefixes or is its dot-delimited subpath
// ("com.acme" matching "com.acme.shared.Money"). An empty prefix matches
// nothing.
func IsInternal(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if prefix != "" && (path == prefix || hasDotPrefix(path, prefix)) {
			return true
		}
	}
	return false
}

// hasDotPrefix reports whether path starts with prefix followed by a dot.
func hasDotPrefix(path, prefix string) bool {
	return len(path) > len(prefix) && path[len(prefix)] == '.' && path[:len(prefix)] == prefix
}
