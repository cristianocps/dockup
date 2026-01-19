// Package policy provides semantic version parsing and comparison.
package policy

import (
	"regexp"
	"strconv"
	"strings"
)

// Version represents a parsed semantic version
type Version struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
	Original   string
	IsValid    bool
}

// semver regex pattern
var semverPattern = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:-([\w.]+))?(?:\+([\w.]+))?$`)

// ParseVersion parses a version string into a Version struct
func ParseVersion(s string) *Version {
	v := &Version{
		Original: s,
	}

	matches := semverPattern.FindStringSubmatch(s)
	if matches == nil {
		return v
	}

	v.IsValid = true

	// Major
	if matches[1] != "" {
		v.Major, _ = strconv.Atoi(matches[1])
	}

	// Minor
	if matches[2] != "" {
		v.Minor, _ = strconv.Atoi(matches[2])
	}

	// Patch
	if matches[3] != "" {
		v.Patch, _ = strconv.Atoi(matches[3])
	}

	// Prerelease
	v.Prerelease = matches[4]

	// Build metadata
	v.Build = matches[5]

	return v
}

// String returns the version as a string
func (v *Version) String() string {
	if !v.IsValid {
		return v.Original
	}

	s := strconv.Itoa(v.Major)
	s += "." + strconv.Itoa(v.Minor)
	s += "." + strconv.Itoa(v.Patch)

	if v.Prerelease != "" {
		s += "-" + v.Prerelease
	}
	if v.Build != "" {
		s += "+" + v.Build
	}

	return s
}

// Compare compares two versions
// Returns -1 if v < other, 0 if v == other, 1 if v > other
func (v *Version) Compare(other *Version) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}

	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}

	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}

	// Prerelease versions have lower precedence
	if v.Prerelease != "" && other.Prerelease == "" {
		return -1
	}
	if v.Prerelease == "" && other.Prerelease != "" {
		return 1
	}
	if v.Prerelease != other.Prerelease {
		if v.Prerelease < other.Prerelease {
			return -1
		}
		return 1
	}

	return 0
}

// LessThan returns true if v < other
func (v *Version) LessThan(other *Version) bool {
	return v.Compare(other) < 0
}

// LessThanOrEqual returns true if v <= other
func (v *Version) LessThanOrEqual(other *Version) bool {
	return v.Compare(other) <= 0
}

// GreaterThan returns true if v > other
func (v *Version) GreaterThan(other *Version) bool {
	return v.Compare(other) > 0
}

// GreaterThanOrEqual returns true if v >= other
func (v *Version) GreaterThanOrEqual(other *Version) bool {
	return v.Compare(other) >= 0
}

// Equal returns true if v == other
func (v *Version) Equal(other *Version) bool {
	return v.Compare(other) == 0
}

// VersionChecker checks versions against constraints
type VersionChecker struct {
	constraints []constraint
	original    string
}

type constraint struct {
	operator string
	version  *Version
}

// NewVersionChecker creates a new version checker from a constraint string
func NewVersionChecker(constraintStr string) (*VersionChecker, error) {
	vc := &VersionChecker{
		original: constraintStr,
	}

	// Handle special cases
	constraintStr = strings.TrimSpace(constraintStr)
	if constraintStr == "" || constraintStr == "*" || constraintStr == "latest" {
		return vc, nil // No constraints
	}

	// Parse constraint parts
	parts := strings.Fields(constraintStr)
	for _, part := range parts {
		c, err := parseConstraint(part)
		if err != nil {
			return nil, err
		}
		vc.constraints = append(vc.constraints, c)
	}

	return vc, nil
}

// parseConstraint parses a single constraint
func parseConstraint(s string) (constraint, error) {
	s = strings.TrimSpace(s)

	// Extract operator
	operators := []string{">=", "<=", "!=", ">", "<", "=", "~", "^"}
	var op string
	var versionStr string

	for _, o := range operators {
		if strings.HasPrefix(s, o) {
			op = o
			versionStr = strings.TrimPrefix(s, o)
			break
		}
	}

	if op == "" {
		op = "="
		versionStr = s
	}

	versionStr = strings.TrimSpace(versionStr)
	version := ParseVersion(versionStr)

	return constraint{
		operator: op,
		version:  version,
	}, nil
}

// Check checks if a version satisfies all constraints
func (vc *VersionChecker) Check(versionStr string) bool {
	if len(vc.constraints) == 0 {
		return true // No constraints
	}

	v := ParseVersion(versionStr)
	if !v.IsValid {
		return true // Can't check invalid versions
	}

	for _, c := range vc.constraints {
		if !c.check(v) {
			return false
		}
	}

	return true
}

// check checks a version against a single constraint
func (c constraint) check(v *Version) bool {
	if !c.version.IsValid {
		return true
	}

	switch c.operator {
	case "=", "":
		return v.Equal(c.version)
	case "!=":
		return !v.Equal(c.version)
	case ">":
		return v.GreaterThan(c.version)
	case ">=":
		return v.GreaterThanOrEqual(c.version)
	case "<":
		return v.LessThan(c.version)
	case "<=":
		return v.LessThanOrEqual(c.version)
	case "~":
		// Tilde: allow patch-level changes
		// ~1.2.3 means >=1.2.3 <1.3.0
		if v.Major != c.version.Major {
			return false
		}
		if v.Minor != c.version.Minor {
			return false
		}
		return v.Patch >= c.version.Patch
	case "^":
		// Caret: allow minor and patch changes
		// ^1.2.3 means >=1.2.3 <2.0.0
		if v.Major != c.version.Major {
			return false
		}
		if v.Minor < c.version.Minor {
			return false
		}
		if v.Minor == c.version.Minor && v.Patch < c.version.Patch {
			return false
		}
		return true
	}

	return true
}

// GetMajorVersions extracts unique major versions from a list of version strings
func GetMajorVersions(versions []string) []int {
	majors := make(map[int]bool)
	for _, v := range versions {
		parsed := ParseVersion(v)
		if parsed.IsValid {
			majors[parsed.Major] = true
		}
	}

	result := make([]int, 0, len(majors))
	for m := range majors {
		result = append(result, m)
	}
	return result
}

// FilterVersions filters versions based on a constraint
func FilterVersions(versions []string, constraint string) []string {
	checker, err := NewVersionChecker(constraint)
	if err != nil {
		return versions
	}

	var filtered []string
	for _, v := range versions {
		if checker.Check(v) {
			filtered = append(filtered, v)
		}
	}
	return filtered
}

// GetLatestVersion returns the latest version from a list
func GetLatestVersion(versions []string) string {
	if len(versions) == 0 {
		return ""
	}

	var latest *Version
	var latestStr string

	for _, v := range versions {
		parsed := ParseVersion(v)
		if !parsed.IsValid {
			continue
		}

		if latest == nil || parsed.GreaterThan(latest) {
			latest = parsed
			latestStr = v
		}
	}

	return latestStr
}
