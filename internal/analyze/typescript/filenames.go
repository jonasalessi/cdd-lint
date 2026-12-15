package typescript

import (
	"path"
	"strings"
)

// Declaration file extensions: a declaration file is a TypeScript file
// whose name ends in one of them.
const (
	extDTS  = ".d.ts"
	extDMTS = ".d.mts"
	extDCTS = ".d.cts"
)

var declarationExtensions = [...]string{extDTS, extDMTS, extDCTS}

// scriptExtensions maps a JavaScript extension written in an import onto
// the TypeScript extension of the file the compiler reads.
var scriptExtensions = map[string]string{".js": extTS, ".jsx": extTSX, ".mjs": extMTS, ".cjs": extCTS}

// scriptDeclarations maps a JavaScript extension written in an import onto
// the extension of the declaration file the compiler reads.
var scriptDeclarations = map[string]string{".js": extDTS, ".jsx": extDTS, ".mjs": extDMTS, ".cjs": extDCTS}

// indexName is the file a directory import resolves to.
const indexName = "index"

// fileCandidates returns the file names the compiler tries for base, in
// order: the names base itself stands for, then base with each extension,
// a source file before a declaration file, then the index files.
func fileCandidates(base string) []string {
	out := namedCandidates(base)
	for _, e := range typeScriptExtensions {
		out = append(out, base+e)
	}
	for _, e := range declarationExtensions {
		out = append(out, base+e)
	}
	return append(out, indexCandidates(base)...)
}

// namedCandidates are base itself when it carries a TypeScript extension,
// and its TypeScript and declaration twins when it carries a JavaScript
// one.
func namedCandidates(base string) []string {
	var out []string
	ext := path.Ext(base)
	if isTypeScriptExt(ext) {
		out = append(out, base)
	}
	if twin, ok := scriptExtensions[ext]; ok {
		stem := strings.TrimSuffix(base, ext)
		out = append(out, stem+twin, stem+scriptDeclarations[ext])
	}
	return out
}

// indexCandidates are the index files of the directory base.
func indexCandidates(base string) []string {
	return []string{
		path.Join(base, indexName+extTS), path.Join(base, indexName+extTSX), path.Join(base, indexName+extDTS),
	}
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
