package config

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"text/template"
)

//go:embed templates/cdd.config.yaml.tmpl
var templateText string

var configTemplate = template.Must(template.New("cdd.config.yaml").Parse(templateText))

// Render writes cfg as a commented cdd.config.yaml. Languages come out in
// specs order, patterns in slice order and items in the language's Items
// order; each item carries the language's Description as an aligned inline
// comment, and the supported items that the first pattern leaves out are
// written as comments. A language cfg names but specs does not know is left
// out.
func Render(cfg *Config, specs []LanguageSpec) ([]byte, error) {
	if cfg == nil {
		return nil, errors.New("config: render: nil config")
	}
	var buf bytes.Buffer
	if err := configTemplate.Execute(&buf, newTemplateData(cfg, specs)); err != nil {
		return nil, fmt.Errorf("config: render: %w", err)
	}
	return buf.Bytes(), nil
}

// templateData is the view model the template ranges over. Every string is
// already quoted and aligned so the template stays a plain document.
type templateData struct {
	Version     int
	ProjectType string
	LimitBand   string
	Units       []languageUnit
	Items       []languageItems
	Limits      []languageLimits
	TestLimits  []languageLimits
	BlockOnCI   bool
	LegacyMode  string
	Timeout     string
	Formats     string
	Format      string
	OutputFile  string
	AutoDetect  bool
	Packages    string
	Include     string
	Exclude     string
	Tests       string
}

// languageUnit is the unit mode of one language.
type languageUnit struct {
	Language Language
	Mode     UnitMode
}

// newTemplateData builds the view model of cfg for the languages in specs.
func newTemplateData(cfg *Config, specs []LanguageSpec) templateData {
	lo, hi := LimitBand(cfg.ProjectType)
	return templateData{
		Version:     cfg.Version,
		ProjectType: cfg.ProjectType,
		LimitBand:   fmt.Sprintf("%d-%d", lo, hi),
		Units:       unitsView(cfg.Units, specs),
		Items:       itemsView(cfg.Items, specs),
		Limits:      limitsView(cfg.ICPLimits, specs, true),
		TestLimits:  limitsView(cfg.TestICPLimits, specs, false),
		BlockOnCI:   cfg.Enforcement.BlockOnCI,
		LegacyMode:  cfg.Enforcement.LegacyMode,
		Timeout:     formatDuration(cfg.Timeout),
		Formats:     strings.Join(ReporterFormats(), ", "),
		Format:      cfg.Reporter.Format,
		OutputFile:  outputFileView(cfg.Reporter.OutputFile),
		AutoDetect:  cfg.InternalCoupling.AutoDetect,
		Packages:    formatList(cfg.InternalCoupling.Packages, 4),
		Include:     formatList(cfg.Include, 2),
		Exclude:     formatList(cfg.Exclude, 2),
		Tests:       formatList(cfg.Tests, 2),
	}
}

// unitsView lists the unit mode of every language in specs order.
func unitsView(units map[Language]UnitMode, specs []LanguageSpec) []languageUnit {
	var out []languageUnit
	for _, spec := range specs {
		if mode, ok := units[spec.ID]; ok {
			out = append(out, languageUnit{Language: spec.ID, Mode: mode})
		}
	}
	return out
}
