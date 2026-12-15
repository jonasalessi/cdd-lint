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

// maxExtendsDepth bounds a chain of extends, so a cycle ends.
const maxExtendsDepth = 8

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
	return newTSConfig(root, settingsOf(doc, root, 0), referencedSettings(doc, root)), nil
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

// settingsOf returns the settings of doc, read in dir, laid over those of
// the files it extends, in order; depth is how many extends led to doc.
func settingsOf(doc tsconfigDocument, dir string, depth int) pathSettings {
	var s pathSettings
	if depth < maxExtendsDepth {
		for _, parent := range doc.Extends {
			s = s.over(extendedSettings(dir, parent, depth+1))
		}
	}
	return s.over(ownSettings(doc.CompilerOptions, dir))
}

// extendedSettings returns the settings of the file a relative extends
// names from dir, adding .json when the name without it is not a file, as
// the compiler does. A package, or a file that does not read, adds nothing.
func extendedSettings(dir, parent string, depth int) pathSettings {
	if !strings.HasPrefix(parent, "./") && !strings.HasPrefix(parent, "../") {
		return pathSettings{}
	}
	file := filepath.Join(dir, filepath.FromSlash(parent))
	doc, err := readDocument(file)
	if errors.Is(err, fs.ErrNotExist) && !strings.HasSuffix(file, ".json") {
		file += ".json"
		doc, err = readDocument(file)
	}
	if err != nil {
		return pathSettings{}
	}
	return settingsOf(doc, filepath.Dir(file), depth)
}

// referencedSettings returns the settings of each configuration that doc,
// read in dir, references. A reference that does not read adds nothing.
func referencedSettings(doc tsconfigDocument, dir string) []pathSettings {
	var out []pathSettings
	for _, ref := range doc.References {
		file := referencedFile(dir, ref.Path)
		if referenced, err := readDocument(file); err == nil {
			out = append(out, settingsOf(referenced, filepath.Dir(file), 0))
		}
	}
	return out
}

// referencedFile is the configuration a project reference names: the file
// itself, or tsconfig.json in the directory it names.
func referencedFile(dir, ref string) string {
	file := filepath.Join(dir, filepath.FromSlash(ref))
	if info, err := os.Stat(file); err == nil && info.IsDir() {
		return filepath.Join(file, tsconfigName)
	}
	return file
}
