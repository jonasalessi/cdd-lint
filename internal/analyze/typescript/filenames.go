package typescript

import (
	"path"
	"strings"
)

// scriptExtensions maps a JavaScript extension written in an import onto
// the TypeScript extension of the file the compiler reads.
var scriptExtensions = map[string]string{".js": extTS, ".jsx": extTSX, ".mjs": extMTS, ".cjs": extCTS}

// indexName is the file a directory import resolves to.
const indexName = "index"

// fileCandidates returns the file names the compiler tries for base, in
// order: base itself when it carries a TypeScript extension, its
// TypeScript twin for a JavaScript extension, then each extension and the
// index files.
func fileCandidates(base string) []string {
	var out []string
	ext := path.Ext(base)
	if isTypeScriptExt(ext) {
		out = append(out, base)
	}
	if twin, ok := scriptExtensions[ext]; ok {
		out = append(out, strings.TrimSuffix(base, ext)+twin)
	}
	for _, e := range typeScriptExtensions {
		out = append(out, base+e)
	}
	return append(out, path.Join(base, indexName+extTS), path.Join(base, indexName+extTSX))
}

// isTypeScriptExt reports whether ext is one the analyzer reads.
func isTypeScriptExt(ext string) bool {
	for _, e := range typeScriptExtensions {
		if ext == e {
			return true
		}
	}
	return false
}

// assetExtensions are the non-code files a bundler lets a module import.
var assetExtensions = map[string]bool{
	".css": true, ".scss": true, ".sass": true, ".less": true, ".svg": true, ".png": true,
	".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true, ".json": true,
	".html": true, ".md": true, ".txt": true, ".woff": true, ".woff2": true, ".ttf": true,
	".yaml": true, ".yml": true, ".graphql": true, ".gql": true,
}

// isAsset reports whether spec names a non-code file.
func isAsset(spec string) bool {
	return assetExtensions[strings.ToLower(path.Ext(spec))]
}
