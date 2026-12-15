package typescript

import "path/filepath"

// pathSettings are baseUrl and paths after a chain of extends, each with
// the directory it is relative to, as file system paths.
type pathSettings struct {
	// baseURL is empty when no file of the chain sets it.
	baseURL string
	paths   map[string][]string
	// pathsDir is the directory of the file that set paths.
	pathsDir string
}

// ownSettings are the settings a file in dir sets itself.
func ownSettings(opts compilerOptions, dir string) pathSettings {
	s := pathSettings{paths: opts.Paths}
	if opts.BaseURL != nil {
		s.baseURL = filepath.Join(dir, filepath.FromSlash(*opts.BaseURL))
	}
	if opts.Paths != nil {
		s.pathsDir = dir
	}
	return s
}

// over lays top over s: each setting top has wins.
func (s pathSettings) over(top pathSettings) pathSettings {
	if top.baseURL != "" {
		s.baseURL = top.baseURL
	}
	if top.paths != nil {
		s.paths, s.pathsDir = top.paths, top.pathsDir
	}
	return s
}

// targetsDir is the directory paths targets are relative to: baseUrl when
// it is set, else the directory of the file that set paths.
func (s pathSettings) targetsDir() string {
	if s.baseURL != "" {
		return s.baseURL
	}
	return s.pathsDir
}
