package typescript

import (
	"path/filepath"
	"strings"
)

// maxDocuments bounds the configuration files one tsconfig.json leads to
// through extends and references.
const maxDocuments = 256

// opener reads the configuration a name stands for and returns it with the
// file it was read from.
type opener func(name string) (tsconfigDocument, string, error)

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

// follow returns the settings of the configuration name stands for. A file
// its own chain leads back to, or one past the cap, adds nothing.
func (r *chainReader) follow(name string, open opener) pathSettings {
	if s, read := r.settings[name]; read {
		return s
	}
	if r.reading[name] || r.left == 0 {
		return pathSettings{}
	}
	r.left--
	r.settings[name] = r.read(name, open)
	return r.settings[name]
}

// read opens name and lays its settings over those of the files it extends.
// A file that does not read adds nothing.
func (r *chainReader) read(name string, open opener) pathSettings {
	r.reading[name] = true
	defer delete(r.reading, name)
	doc, file, err := open(name)
	if err != nil {
		return pathSettings{}
	}
	return r.settingsOf(doc, filepath.Dir(file))
}

// settingsOf returns the settings of doc, read in dir, laid over those of
// the files it extends, in order.
func (r *chainReader) settingsOf(doc tsconfigDocument, dir string) pathSettings {
	var s pathSettings
	for _, parent := range doc.Extends {
		s = s.over(r.extended(dir, parent))
	}
	return s.over(ownSettings(doc.CompilerOptions, dir))
}

// extended returns the settings of the file a relative extends names from
// dir. A package adds nothing.
func (r *chainReader) extended(dir, parent string) pathSettings {
	if !strings.HasPrefix(parent, "./") && !strings.HasPrefix(parent, "../") {
		return pathSettings{}
	}
	return r.follow(filepath.Join(dir, filepath.FromSlash(parent)), openExtended)
}

// referenced returns the settings of each configuration that doc, read in
// dir, references, once per file it names.
func (r *chainReader) referenced(doc tsconfigDocument, dir string) []pathSettings {
	named := map[string]bool{}
	var out []pathSettings
	for _, ref := range doc.References {
		name := filepath.Join(dir, filepath.FromSlash(ref.Path))
		if !named[name] {
			named[name] = true
			out = append(out, r.follow(name, openReferenced))
		}
	}
	return out
}
