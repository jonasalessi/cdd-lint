package clierror

import (
	"io/fs"
	"strings"
)

// The catalog. E1xxx is about what the user gave cdd, E2xxx about where it
// runs. docs/errors.md has one section per code.
var (
	ConfigNotFound   = Def{Code: "E1001", Title: "Configuration file not found"}
	ConfigInvalid    = Def{Code: "E1002", Title: "Configuration file is invalid"}
	InvalidUsage     = Def{Code: "E1003", Title: "Invalid usage"}
	ConfigExists     = Def{Code: "E1004", Title: "Configuration file already exists"}
	NoLanguage       = Def{Code: "E1005", Title: "No language detected"}
	PermissionDenied = Def{Code: "E2001", Title: "Permission denied"}
	AnalysisTimeout  = Def{Code: "E2002", Title: "Analysis timeout"}
	NotRepository    = Def{Code: "E2003", Title: "Not a git repository"}
)

// Catalog lists every entry in code order.
func Catalog() []Def {
	return []Def{
		ConfigNotFound, ConfigInvalid, InvalidUsage, ConfigExists, NoLanguage,
		PermissionDenied, AnalysisTimeout, NotRepository,
	}
}

// NewConfigNotFound reports that there is no configuration at path.
func NewConfigNotFound(path string, cause error) *Error {
	return &Error{
		Def:     ConfigNotFound,
		Message: path,
		Hint:    "Run `cdd init` to create one, or pass `--config <path>`.",
		Cause:   cause,
	}
}

// NewConfigInvalid reports a configuration cdd cannot use. The detail names
// the file and what is wrong in it.
func NewConfigInvalid(detail string, cause error) *Error {
	return &Error{
		Def:     ConfigInvalid,
		Message: detail,
		Hint:    "Correct the settings named above and run the command again.",
		Cause:   cause,
	}
}

// NewConfigOutdated reports a configuration of another schema version,
// which is replaced rather than corrected.
func NewConfigOutdated(detail, advice string, cause error) *Error {
	return &Error{Def: ConfigInvalid, Message: detail, Hint: advice, Cause: cause}
}

// NewInvalidUsage reports flags or arguments the command cannot accept.
func NewInvalidUsage(cause error, hint string) *Error {
	return &Error{Def: InvalidUsage, Message: cause.Error(), Hint: hint, Cause: cause}
}

// NewConfigExists reports that cdd init would replace the file at path.
func NewConfigExists(path string, cause error) *Error {
	return &Error{
		Def:     ConfigExists,
		Message: path,
		Hint:    "Pass `--force` to overwrite it, or `--output <path>` to write another file.",
		Cause:   cause,
	}
}

// NewNoLanguage reports that cdd init found nothing to configure.
func NewNoLanguage() *Error {
	return &Error{
		Def:     NoLanguage,
		Message: "no source file of a supported language was found here",
		Hint:    "Pass `--languages` to pick them; `cdd init --help` lists the ids.",
	}
}

// NewPermissionDenied reports a file or directory the user may not use. The
// title already says why, so the message drops that ending of the cause.
func NewPermissionDenied(cause error) *Error {
	return &Error{
		Def:     PermissionDenied,
		Message: strings.TrimSuffix(cause.Error(), ": "+fs.ErrPermission.Error()),
		Hint:    "Give your user access to that path and run the command again.",
		Cause:   cause,
	}
}

// NewAnalysisTimeout reports a run its time budget cut short.
func NewAnalysisTimeout(cause error) *Error {
	return &Error{
		Def:     AnalysisTimeout,
		Message: cause.Error(),
		Hint:    "Raise `timeout` in the configuration, or check fewer paths.",
		Cause:   cause,
	}
}

// NewNotRepository reports a git command run outside a repository.
func NewNotRepository(cause error) *Error {
	return &Error{
		Def:     NotRepository,
		Message: "the working directory is outside any repository",
		Hint:    "Run the command inside a repository, or create one with `git init`.",
		Cause:   cause,
	}
}
