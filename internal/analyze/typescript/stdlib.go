package typescript

import "strings"

// nodeBuiltins are the modules the Node.js runtime ships, importable without
// the "node:" prefix. Deno and Bun standard libraries are out of scope: they
// are imported from URLs or from "bun:" specifiers, which stay external.
var nodeBuiltins = map[string]bool{
	"assert": true, "async_hooks": true, "buffer": true, "child_process": true,
	"cluster": true, "console": true, "constants": true, "crypto": true,
	"dgram": true, "diagnostics_channel": true, "dns": true, "domain": true,
	"events": true, "fs": true, "http": true, "http2": true, "https": true,
	"inspector": true, "module": true, "net": true, "os": true, "path": true,
	"perf_hooks": true, "process": true, "punycode": true, "querystring": true,
	"readline": true, "repl": true, "stream": true, "string_decoder": true,
	"sys": true, "timers": true, "tls": true, "trace_events": true,
	"tty": true, "url": true, "util": true, "v8": true, "vm": true,
	"wasi": true, "worker_threads": true, "zlib": true,
}

// nodePrefix marks a Node.js built-in specifier.
const nodePrefix = "node:"

// isBuiltin reports whether spec names a Node.js built-in module. The
// "node:" prefix is authoritative, so "node:test" and "node:sqlite" are
// covered without listing them; a bare specifier is a built-in when its
// first slash-delimited segment is one, which admits the submodules
// "fs/promises", "path/posix", "stream/web" and "timers/promises" while
// leaving "node-fetch" and "@types/node" external.
func isBuiltin(spec string) bool {
	if strings.HasPrefix(spec, nodePrefix) {
		return true
	}
	root, _, _ := strings.Cut(spec, "/")
	return nodeBuiltins[root]
}

// iterationMethods are the higher-order iteration methods of the standard
// Array, Map, Set and iterator prototypes.
var iterationMethods = map[string]bool{
	"map": true, "filter": true, "find": true, "findIndex": true, "findLast": true,
	"findLastIndex": true, "reduce": true, "reduceRight": true, "forEach": true,
	"some": true, "every": true, "flatMap": true, "sort": true, "toSorted": true,
}

// callbackMethods are the standard methods and functions whose arguments
// are callbacks: the iteration methods, the Promise handlers, event
// listeners and timers.
var callbackMethods = map[string]bool{
	"map": true, "filter": true, "find": true, "findIndex": true, "some": true, "every": true,
	"reduce": true, "reduceRight": true, "flatMap": true, "forEach": true, "sort": true,
	"then": true, "catch": true, "finally": true, "addEventListener": true,
	"setTimeout": true, "setInterval": true,
}

// promiseCatchMethod is the Promise prototype method that handles a
// rejection.
const promiseCatchMethod = "catch"
