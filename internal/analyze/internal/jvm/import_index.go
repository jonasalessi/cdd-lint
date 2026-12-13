package jvm

// importIndex holds the type imports of one file: the path each single-type
// import binds, by the name it binds, and the packages imported on demand.
type importIndex struct {
	single   map[string]string
	onDemand []string
}

// indexImports indexes the type imports among imports. Static imports bring
// in members, not types, so they take no part in type resolution.
func indexImports(imports []Import) importIndex {
	ix := importIndex{single: map[string]string{}}
	for _, imp := range imports {
		ix.add(imp)
	}
	return ix
}

// add records one import.
func (ix *importIndex) add(imp Import) {
	switch {
	case imp.Static:
	case imp.OnDemand:
		ix.onDemand = append(ix.onDemand, imp.Path)
	default:
		ix.single[imp.Binding] = imp.Path
	}
}
