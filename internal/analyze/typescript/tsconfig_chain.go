package typescript

import (
	"path/filepath"
	"slices"
	"strings"
)

// loader reads one configuration file.
type loader func(file string) (tsconfigDocument, error)

// chainReader follows the extends and references of one tsconfig.json. It
// reads each file once, whatever name leads to it, ends a cycle where it
// closes, since the compiler refuses one, and stops once its budget is
// spent.
type chainReader struct {
	settings map[string]pathSettings
	reading  map[string]bool
	budget   chainBudget
}

func newChainReader() *chainReader {
	return &chainReader{settings: map[string]pathSettings{}, reading: map[string]bool{}, budget: newChainBudget()}
}

// follow returns the settings of the configuration file. A file its own
// chain leads back to adds nothing. Callers check that the budget is not
// spent before they name the file.
func (r *chainReader) follow(file string, load loader) pathSettings {
	key := realFile(file)
	if s, read := r.settings[key]; read {
		return s
	}
	if r.reading[key] {
		return pathSettings{}
	}
	r.budget.spendDocument()
	r.reading[key] = true
	defer delete(r.reading, key)
	r.settings[key] = r.read(file, load)
	return r.settings[key]
}

// read loads file and lays its settings over those of the files it
// extends. A file that does not read adds nothing.
func (r *chainReader) read(file string, load loader) pathSettings {
	doc, err := load(file)
	if err != nil {
		return pathSettings{}
	}
	return r.settingsOf(doc, filepath.Dir(file))
}

// load reads and decodes one configuration file within the budget.
func (r *chainReader) load(file string) (tsconfigDocument, error) {
	data, err := r.budget.read(file)
	if err != nil {
		return tsconfigDocument{}, err
	}
	return decodeDocument(data)
}

// settingsOf returns the settings of doc, read in dir, laid over those of
// the files it extends, in order. Once the budget is spent, the rest of
// extends adds nothing and is not looked at.
func (r *chainReader) settingsOf(doc tsconfigDocument, dir string) pathSettings {
	var s pathSettings
	for _, name := range extendedNames(doc.Extends, dir) {
		if r.budget.spent() {
			break
		}
		s = s.over(r.follow(extendedFile(name), r.load))
	}
	return s.over(r.keptSettings(doc.CompilerOptions, dir))
}

// keptSettings are the settings a file in dir sets itself. Paths entries
// past the budget are left out, as if the file set no paths.
func (r *chainReader) keptSettings(opts compilerOptions, dir string) pathSettings {
	if !r.budget.keepPaths(len(opts.Paths)) {
		opts.Paths = nil
	}
	return ownSettings(opts, dir)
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
// dir, references, once per file whatever name leads to it. Once the budget
// is spent, the rest of references adds nothing and is not looked at.
func (r *chainReader) referenced(doc tsconfigDocument, dir string) []pathSettings {
	named := map[string]bool{}
	var out []pathSettings
	for _, name := range referencedNames(doc.References, dir) {
		if r.budget.spent() {
			break
		}
		file := referencedFile(name)
		if key := realFile(file); !named[key] {
			named[key] = true
			out = append(out, r.follow(file, r.load))
		}
	}
	return out
}

// referencedNames returns the cleaned paths the references name from dir,
// in order, each once, so that a repeated name costs no file lookup.
func referencedNames(refs []projectReference, dir string) []string {
	seen := map[string]bool{}
	var names []string
	for _, ref := range refs {
		name := filepath.Join(dir, filepath.FromSlash(ref.Path))
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}
