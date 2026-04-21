// Package rules defines the types and the loader for Heimdal detection
// rules. Three dialects are supported:
//
//   - Sigma (YAML) — parsed to the native form at load time.
//   - YARA-L subset — parsed via internal DSL.
//   - Heimdal Native (YAML) — native form with scoring hooks.
//
// This package only declares the wire types. The evaluator lives in
// apps/engine-correlator.
package rules

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// Format identifies the source dialect of a rule.
type Format string

const (
	FormatSigma         Format = "sigma"
	FormatYaraL         Format = "yaral"
	FormatHeimdalNative Format = "heimdal"
)

// Severity maps to hcs.Severity at runtime; duplicated here so this
// package does not depend on the hcs module.
type Severity string

const (
	SevInfo     Severity = "info"
	SevLow      Severity = "low"
	SevMedium   Severity = "medium"
	SevHigh     Severity = "high"
	SevCritical Severity = "critical"
)

// MitreRef on a rule.
type MitreRef struct {
	TacticID    string `yaml:"tactic_id" json:"tactic_id"`
	TechniqueID string `yaml:"technique_id" json:"technique_id"`
}

// ScoreModifier is a conditional adjustment applied to the base score.
type ScoreModifier struct {
	When  string `yaml:"when" json:"when"`
	Delta int    `yaml:"delta" json:"delta"`
}

// ScoreConfig describes how an alert's dynamic score is computed.
type ScoreConfig struct {
	Base      int             `yaml:"base" json:"base"`
	Modifiers []ScoreModifier `yaml:"modifiers,omitempty" json:"modifiers,omitempty"`
	HalfLife  time.Duration   `yaml:"half_life,omitempty" json:"half_life,omitempty"`
}

// Rule is the native, format-agnostic representation used by the
// correlator after loading from any source dialect.
type Rule struct {
	ID          string     `yaml:"id" json:"id"`
	Name        string     `yaml:"name" json:"name"`
	Description string     `yaml:"description,omitempty" json:"description,omitempty"`
	Author      string     `yaml:"author,omitempty" json:"author,omitempty"`
	Version     string     `yaml:"version,omitempty" json:"version,omitempty"`
	Format      Format     `yaml:"format" json:"format"`
	Severity    Severity   `yaml:"severity" json:"severity"`
	Tags        []string   `yaml:"tags,omitempty" json:"tags,omitempty"`
	Mitre       []MitreRef `yaml:"mitre,omitempty" json:"mitre,omitempty"`

	// Detection expression — dialect-specific interpretation.
	// For Heimdal Native: CEL-like expression.
	// For Sigma: compiled from detection: block at load.
	Expression string `yaml:"when" json:"when"`

	// Aggregation window (0 = per-event).
	Window    time.Duration `yaml:"window,omitempty" json:"window,omitempty"`
	Threshold int           `yaml:"threshold,omitempty" json:"threshold,omitempty"`
	GroupBy   []string      `yaml:"group_by,omitempty" json:"group_by,omitempty"`

	// Score.
	Score ScoreConfig `yaml:"score,omitempty" json:"score,omitempty"`

	// Raw source for replay / debugging.
	RawSource string `yaml:"-" json:"raw_source,omitempty"`
}

// Validate performs structural checks.
func (r *Rule) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("rule.id required")
	}
	if r.Name == "" {
		return fmt.Errorf("rule.name required")
	}
	if r.Expression == "" {
		return fmt.Errorf("rule.when expression required")
	}
	switch r.Severity {
	case SevInfo, SevLow, SevMedium, SevHigh, SevCritical, "":
	default:
		return fmt.Errorf("rule.severity invalid: %s", r.Severity)
	}
	return nil
}

// LoadYAML parses a Heimdal-native YAML rule.
func LoadYAML(data []byte) (*Rule, error) {
	var r Rule
	if err := yaml.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("unmarshal rule: %w", err)
	}
	if r.Format == "" {
		r.Format = FormatHeimdalNative
	}
	r.RawSource = string(data)
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}
