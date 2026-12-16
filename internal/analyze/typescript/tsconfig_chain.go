package typescript

import (
	"path/filepath"
	"slices"
	"strings"
)

// maxDocuments bounds the configuration files one tsconfig.json leads to
// through extends and references.
const maxDocuments = 256

// loader reads one configuration file.
type loader func(file string) (tsconfigDocument, error)

// chainReader follows the extends and references of one tsconfig.json. It
// reads each file once, ends a cycle where it closes, since the compiler
// refuses one, and reads at most maxDocuments files.
type chainReader struct {
	settings map[string]pathSettings
	reading  map[string]bool
	left     int
}

func newChainReader() *chainReader {
	return &chainReader{settings: map[string]pathSettings{}, reading: map[string]bool{}, left: maxDocuments}
}

// follow returns the settings of the configuration file. A file its own
// chain leads back to, or one past the cap, adds nothing.
func (r *chainReader) follow(file string, load loader) pathSettings {
	if s, read := r.settings[file]; read {
		return s
	}
	if r.reading[file] || r.left == 0 {
		return pathSettings{}
	}
	r.left--
	r.settings[file] = r.read(file, load)
	return r.settings[file]
}

// read loads file and lays its settings over those of the files it
// extends. A file that does not read adds nothing.
func (r *chainReader) read(file string, load loader) pathSettings {
	r.reading[file] = true
	defer delete(r.reading, file)
	doc, err := load(file)
	if err != nil {
		return pathSettings{}
	}
	return r.settingsOf(doc, filepath.Dir(file))
}

// settingsOf returns the settings of doc, read in dir, laid over those of
// the files it extends, in order.
func (r *chainReader) settingsOf(doc tsconfigDocument, dir string) pathSettings {
	var s pathSettings
	for _, name := range extendedNames(doc.Extends, dir) {
		s = s.over(r.follow(extendedFile(name), readDocument))
	}
	return s.over(ownSettings(doc.CompilerOptions, dir))
}

// extendedNames returns the paths the relative entries of extends name
// from dir, in order, each once at its last place: a later extends wins,
// so an earlier copy of it changes nothing. A package is left out.
func extendedNames(extends []string, dir string) []string {
	seen := map[string]bool{}
	var names []string
	for _, parent := range slices.Backward(extends) {
		name := filepath.Join(dir, filepath.FromSlash(parent))
		if namesAFile(parent) && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	slices.Reverse(names)
	return names
}

// namesAFile reports whether an extends names a file rather than a
// package.
func namesAFile(parent string) bool {
	return strings.HasPrefix(parent, "./") || strings.HasPrefix(parent, "../")
}

// referenced returns the settings of each configuration that doc, read in
// dir, references, once per file.
func (r *chainReader) referenced(doc tsconfigDocument, dir string) []pathSettings {
	named := map[string]bool{}
	var out []pathSettings
	for _, ref := range doc.References {
		file := referencedFile(filepath.Join(dir, filepath.FromSlash(ref.Path)))
		if !named[file] {
			named[file] = true
			out = append(out, r.follow(file, readDocument))
		}
	}
	return out
}
