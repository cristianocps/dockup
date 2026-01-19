// Package policy provides rule-based version filtering.
package policy

import (
	"regexp"
	"strings"
)

// Rule represents a version filtering rule
type Rule interface {
	// Match returns true if the version matches the rule
	Match(version string) bool

	// String returns a string representation of the rule
	String() string
}

// RuleSet is a collection of rules
type RuleSet struct {
	rules    []Rule
	matchAll bool // If true, all rules must match; if false, any rule matching is enough
}

// NewRuleSet creates a new rule set
func NewRuleSet(matchAll bool) *RuleSet {
	return &RuleSet{
		matchAll: matchAll,
	}
}

// AddRule adds a rule to the set
func (rs *RuleSet) AddRule(r Rule) {
	rs.rules = append(rs.rules, r)
}

// Match checks if a version matches the rule set
func (rs *RuleSet) Match(version string) bool {
	if len(rs.rules) == 0 {
		return true
	}

	if rs.matchAll {
		for _, r := range rs.rules {
			if !r.Match(version) {
				return false
			}
		}
		return true
	}

	// Any match
	for _, r := range rs.rules {
		if r.Match(version) {
			return true
		}
	}
	return false
}

// RegexRule matches versions against a regular expression
type RegexRule struct {
	pattern *regexp.Regexp
	raw     string
}

// NewRegexRule creates a new regex rule
func NewRegexRule(pattern string) (*RegexRule, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &RegexRule{
		pattern: re,
		raw:     pattern,
	}, nil
}

// Match checks if the version matches the regex
func (r *RegexRule) Match(version string) bool {
	return r.pattern.MatchString(version)
}

// String returns the regex pattern
func (r *RegexRule) String() string {
	return "regex:" + r.raw
}

// PrefixRule matches versions with a specific prefix
type PrefixRule struct {
	prefix string
}

// NewPrefixRule creates a new prefix rule
func NewPrefixRule(prefix string) *PrefixRule {
	return &PrefixRule{prefix: prefix}
}

// Match checks if the version has the prefix
func (r *PrefixRule) Match(version string) bool {
	return strings.HasPrefix(version, r.prefix)
}

// String returns the prefix
func (r *PrefixRule) String() string {
	return "prefix:" + r.prefix
}

// SuffixRule matches versions with a specific suffix
type SuffixRule struct {
	suffix string
}

// NewSuffixRule creates a new suffix rule
func NewSuffixRule(suffix string) *SuffixRule {
	return &SuffixRule{suffix: suffix}
}

// Match checks if the version has the suffix
func (r *SuffixRule) Match(version string) bool {
	return strings.HasSuffix(version, r.suffix)
}

// String returns the suffix
func (r *SuffixRule) String() string {
	return "suffix:" + r.suffix
}

// ExcludeRule excludes versions matching a pattern
type ExcludeRule struct {
	pattern string
	regex   *regexp.Regexp
}

// NewExcludeRule creates a new exclude rule
func NewExcludeRule(pattern string) (*ExcludeRule, error) {
	// Convert glob-like pattern to regex
	regexPattern := globToRegex(pattern)
	re, err := regexp.Compile(regexPattern)
	if err != nil {
		return nil, err
	}
	return &ExcludeRule{
		pattern: pattern,
		regex:   re,
	}, nil
}

// Match returns true if the version does NOT match the pattern
func (r *ExcludeRule) Match(version string) bool {
	return !r.regex.MatchString(version)
}

// String returns the exclude pattern
func (r *ExcludeRule) String() string {
	return "exclude:" + r.pattern
}

// MajorVersionRule matches versions with a specific major version
type MajorVersionRule struct {
	major int
}

// NewMajorVersionRule creates a new major version rule
func NewMajorVersionRule(major int) *MajorVersionRule {
	return &MajorVersionRule{major: major}
}

// Match checks if the version has the major version
func (r *MajorVersionRule) Match(version string) bool {
	v := ParseVersion(version)
	if !v.IsValid {
		return false
	}
	return v.Major == r.major
}

// String returns the major version
func (r *MajorVersionRule) String() string {
	return "major:" + string(rune('0'+r.major))
}

// SemverConstraintRule matches versions against a semver constraint
type SemverConstraintRule struct {
	constraint string
	checker    *VersionChecker
}

// NewSemverConstraintRule creates a new semver constraint rule
func NewSemverConstraintRule(constraint string) (*SemverConstraintRule, error) {
	checker, err := NewVersionChecker(constraint)
	if err != nil {
		return nil, err
	}
	return &SemverConstraintRule{
		constraint: constraint,
		checker:    checker,
	}, nil
}

// Match checks if the version satisfies the constraint
func (r *SemverConstraintRule) Match(version string) bool {
	return r.checker.Check(version)
}

// String returns the constraint
func (r *SemverConstraintRule) String() string {
	return "semver:" + r.constraint
}

// ExcludePrerelease excludes prerelease versions
type ExcludePrereleaseRule struct{}

// NewExcludePrereleaseRule creates a new exclude prerelease rule
func NewExcludePrereleaseRule() *ExcludePrereleaseRule {
	return &ExcludePrereleaseRule{}
}

// Match returns true if the version is not a prerelease
func (r *ExcludePrereleaseRule) Match(version string) bool {
	v := ParseVersion(version)
	if !v.IsValid {
		return true // Can't determine, allow
	}
	return v.Prerelease == ""
}

// String returns the rule description
func (r *ExcludePrereleaseRule) String() string {
	return "exclude-prerelease"
}

// LatestOnlyRule only matches "latest" tag
type LatestOnlyRule struct{}

// NewLatestOnlyRule creates a new latest-only rule
func NewLatestOnlyRule() *LatestOnlyRule {
	return &LatestOnlyRule{}
}

// Match returns true if the version is "latest"
func (r *LatestOnlyRule) Match(version string) bool {
	return strings.ToLower(version) == "latest"
}

// String returns the rule description
func (r *LatestOnlyRule) String() string {
	return "latest-only"
}

// globToRegex converts a glob pattern to a regex pattern
func globToRegex(glob string) string {
	// Escape regex special characters except * and ?
	special := []string{".", "+", "^", "$", "(", ")", "[", "]", "{", "}", "|", "\\"}
	result := glob
	for _, s := range special {
		result = strings.ReplaceAll(result, s, "\\"+s)
	}

	// Convert glob wildcards to regex
	result = strings.ReplaceAll(result, "*", ".*")
	result = strings.ReplaceAll(result, "?", ".")

	return "^" + result + "$"
}

// ParseRuleFromString parses a rule from a string specification
func ParseRuleFromString(spec string) (Rule, error) {
	spec = strings.TrimSpace(spec)

	// Check for rule type prefix
	if strings.HasPrefix(spec, "regex:") {
		return NewRegexRule(strings.TrimPrefix(spec, "regex:"))
	}
	if strings.HasPrefix(spec, "prefix:") {
		return NewPrefixRule(strings.TrimPrefix(spec, "prefix:")), nil
	}
	if strings.HasPrefix(spec, "suffix:") {
		return NewSuffixRule(strings.TrimPrefix(spec, "suffix:")), nil
	}
	if strings.HasPrefix(spec, "exclude:") {
		return NewExcludeRule(strings.TrimPrefix(spec, "exclude:"))
	}
	if spec == "no-prerelease" || spec == "exclude-prerelease" {
		return NewExcludePrereleaseRule(), nil
	}
	if spec == "latest" || spec == "latest-only" {
		return NewLatestOnlyRule(), nil
	}

	// Default: treat as semver constraint
	return NewSemverConstraintRule(spec)
}
