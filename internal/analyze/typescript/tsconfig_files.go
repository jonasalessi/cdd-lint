package typescript

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// tsconfigName is the compiler configuration read from the project root.
const tsconfigName = "tsconfig.json"

// errNotJSON is a configuration file that does not parse, even after
// comments and trailing commas are removed.
var errNotJSON = errors.New("tsconfig does not parse")

// tsconfigDocument is the JSON shape a tsconfig file is decoded into.
type tsconfigDocument struct {
	Extends         extendsList        `json:"extends"`
	References      []projectReference `json:"references"`
	CompilerOptions compilerOptions    `json:"compilerOptions"`
}

// compilerOptions is the part of compilerOptions that maps specifiers.
type compilerOptions struct {
	BaseURL *string             `json:"baseUrl"`
	Paths   map[string][]string `json:"paths"`
}

// projectReference is one entry of references: a configuration file, or a
// directory that holds tsconfig.json.
type projectReference struct {
	Path string `json:"path"`
}

// extendsList is extends: one file or, since TypeScript 5.0, a list. Any
// other value extends nothing.
type extendsList []string

// UnmarshalJSON reads a string or a list of strings.
func (e *extendsList) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*e = extendsList{one}
		return nil
	}
	var many []string
	if json.Unmarshal(data, &many) == nil {
		*e = many
	}
	return nil
}

// readTSConfig reads <root>/tsconfig.json, the files it extends and the
// paths of the configurations it references. A missing root file, or one
// that does not parse, is an empty configuration rather than an error; one
// that cannot be read, is not a regular file or is larger than
// maxChainBytes is an error.
func readTSConfig(root string) (tsconfig, error) {
	file := filepath.Join(root, tsconfigName)
	chain := newChainReader()
	doc, err := chain.load(file)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotJSON) {
		return tsconfig{}, nil
	}
	if err != nil {
		return tsconfig{}, err
	}
	own := chain.follow(file, func(string) (tsconfigDocument, error) { return doc, nil })
	return newTSConfig(root, own, chain.referenced(doc, root)), nil
}

// decodeDocument decodes the content of one configuration file.
func decodeDocument(data []byte) (tsconfigDocument, error) {
	var doc tsconfigDocument
	if json.Unmarshal(stripJSONC(data), &doc) != nil {
		return tsconfigDocument{}, errNotJSON
	}
	return doc, nil
}

// extendedFile is the file an extends names: the name, or the name with
// .json added when the name without it is not a file, as the compiler does.
func extendedFile(name string) string {
	if !isRegularFile(name) && !strings.HasSuffix(name, ".json") {
		return name + ".json"
	}
	return name
}

// isRegularFile reports whether name is a regular file, through any
// symlink.
func isRegularFile(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular()
}

// realFile is file with its symlinks resolved, so that every name of one
// file is one key. A name that does not resolve is its own key.
func realFile(file string) string {
	if resolved, err := filepath.EvalSymlinks(file); err == nil {
		return resolved
	}
	return file
}

// referencedFile is the configuration a project reference names: the file
// itself, or tsconfig.json in the directory it names.
func referencedFile(name string) string {
	if info, err := os.Stat(name); err == nil && info.IsDir() {
		return filepath.Join(name, tsconfigName)
	}
	return name
}
