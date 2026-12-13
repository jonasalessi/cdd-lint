package analyze

import (
	"path"
	"slices"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// assembledUnit is one unit with every member fragment merged in.
type assembledUnit struct {
	lang config.Language
	unit Unit
	// files are the files of the unit, the declaration file first.
	files []string
}

// declFile is the file that declares the unit.
func (u *assembledUnit) declFile() string {
	return u.files[0]
}

// addFile records path as a file of the unit.
func (u *assembledUnit) addFile(path string) {
	if !slices.Contains(u.files, path) {
		u.files = append(u.files, path)
	}
}

// join merges the code of part, found in path, into the unit.
func (u *assembledUnit) join(path string, part Unit) {
	u.unit.Occurrences = append(u.unit.Occurrences, part.Occurrences...)
	u.unit.Sightings = append(u.unit.Sightings, part.Sightings...)
	u.unit.Doubts = append(u.unit.Doubts, part.Doubts...)
	u.addFile(path)
}

// ownerKey identifies a type unit across the files of one language.
type ownerKey struct {
	lang config.Language
	key  UnitKey
}

// assembler merges member fragments into the unit they belong to.
type assembler struct {
	units []*assembledUnit
	byKey map[ownerKey]*assembledUnit
}

// assemble returns every unit of the resolved files, in path order, with
// each member fragment merged into the unit whose key it names. Type units
// that share a key in one directory, such as one type declared in two files
// behind build tags, are one unit: the first declaration file in path order
// owns it and the others join it like fragments. A fragment whose owner is missing
// becomes the unit itself, so no code goes unmeasured.
func assemble(resolved []resolvedFile) []*assembledUnit {
	a := &assembler{byKey: map[ownerKey]*assembledUnit{}}
	for _, r := range resolved {
		a.addOwners(r)
	}
	for _, r := range resolved {
		a.addFragments(r)
	}
	return a.units
}

func (a *assembler) addOwners(r resolvedFile) {
	for _, u := range r.result.Units {
		if u.AttachTo == nil {
			a.addOwner(r.lang, r.path, withPath(u, r.path))
		}
	}
}

// addOwner records u as a unit, or joins it to its twin: the unit that
// already holds its key, declared in the same directory. Two types that
// share a key in different directories, such as one class in two modules,
// stay two units; fragments join the first.
func (a *assembler) addOwner(lang config.Language, path string, u Unit) {
	k := ownerKey{lang: lang, key: u.Key}
	first, taken := a.byKey[k]
	if taken && sameDir(first.declFile(), path) {
		first.join(path, u)
		return
	}
	owner := &assembledUnit{lang: lang, unit: u, files: []string{path}}
	a.units = append(a.units, owner)
	if !taken && u.Key != (UnitKey{}) {
		a.byKey[k] = owner
	}
}

// sameDir reports whether two root-relative paths are in one directory.
func sameDir(a, b string) bool {
	return path.Dir(a) == path.Dir(b)
}

func (a *assembler) addFragments(r resolvedFile) {
	for _, u := range r.result.Units {
		if u.AttachTo != nil {
			a.attach(r, withPath(u, r.path))
		}
	}
}

// attach merges one fragment into its owner, or promotes it to the owner.
func (a *assembler) attach(r resolvedFile, fragment Unit) {
	owner, ok := a.byKey[ownerKey{lang: r.lang, key: *fragment.AttachTo}]
	if !ok {
		fragment.Key, fragment.AttachTo = *fragment.AttachTo, nil
		a.addOwner(r.lang, r.path, fragment)
		return
	}
	owner.join(r.path, fragment)
}

// withPath sets path on the occurrences that do not name their file.
func withPath(u Unit, path string) Unit {
	occurrences := slices.Clone(u.Occurrences)
	for i := range occurrences {
		if occurrences[i].Path == "" {
			occurrences[i].Path = path
		}
	}
	u.Occurrences = occurrences
	return u
}
