package typescript

import (
	"encoding/json"
	"errors"
	"fmt"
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
// that does not parse, is an empty configuration rather than an error.
func readTSConfig(root string) (tsconfig, error) {
	file := filepath.Join(root, tsconfigName)
	doc, err := readDocument(file)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotJSON) {
		return tsconfig{}, nil
	}
	if err != nil {
		return tsconfig{}, err
	}
	chain := newChainReader()
	own := chain.follow(file, func(string) (tsconfigDocument, error) { return doc, nil })
	return newTSConfig(root, own, chain.referenced(doc, root)), nil
}

// readDocument decodes one configuration file.
func readDocument(file string) (tsconfigDocument, error) {
	if err := requireRegular(file); err != nil {
		return tsconfigDocument{}, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return tsconfigDocument{}, err
	}
	var doc tsconfigDocument
	if json.Unmarshal(stripJSONC(data), &doc) != nil {
		return tsconfigDocument{}, errNotJSON
	}
	return doc, nil
}

// requireRegular fails for anything but a regular file. A directory, a
// device or a pipe is no configuration file, so its error wraps
// fs.ErrNotExist.
func requireRegular(file string) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file: %w", file, fs.ErrNotExist)
	}
	return nil
}

// extendedFile is the file an extends names: the name, or the name with
// .json added when the name without it is not a file, as the compiler does.
func extendedFile(name string) string {
	if errors.Is(requireRegular(name), fs.ErrNotExist) && !strings.HasSuffix(name, ".json") {
		return name + ".json"
	}
	return name
}

// referencedFile is the configuration a project reference names: the file
// itself, or tsconfig.json in the directory it names.
func referencedFile(name string) string {
	if info, err := os.Stat(name); err == nil && info.IsDir() {
		return filepath.Join(name, tsconfigName)
	}
	return name
}
