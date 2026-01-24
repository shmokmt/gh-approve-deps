package approvedeps

import (
	"github.com/Masterminds/semver/v3"
)

// UpdateType represents the type of version update
type UpdateType string

const (
	UpdateTypePatch        UpdateType = "patch"
	UpdateTypeMinor        UpdateType = "minor"
	UpdateTypeMajor        UpdateType = "major"
	UpdateTypePatchOrMinor UpdateType = "patch/minor" // When from version is unknown
	UpdateTypeUnknown      UpdateType = "unknown"
)

// AllowedLevel represents what update types are allowed
type AllowedLevel int

const (
	PatchOnly AllowedLevel = iota
	MinorOrPatch
	AllUpdates
)

// ParseVersion parses a version string into a semver Version
func ParseVersion(version string) (*semver.Version, error) {
	return semver.NewVersion(version)
}

// CompareUpdateType determines the update type between two versions
func CompareUpdateType(from, to string) UpdateType {
	// If from version is unknown, we can't determine the exact update type
	// Return Unknown to require explicit --major flag for safety
	if from == "" {
		return UpdateTypeUnknown
	}

	fromVer, err := ParseVersion(from)
	if err != nil {
		return UpdateTypeUnknown
	}

	toVer, err := ParseVersion(to)
	if err != nil {
		return UpdateTypeUnknown
	}

	if toVer.Major() > fromVer.Major() {
		return UpdateTypeMajor
	}

	if toVer.Minor() > fromVer.Minor() {
		return UpdateTypeMinor
	}

	if toVer.Patch() > fromVer.Patch() {
		return UpdateTypePatch
	}

	// Versions are the same or to < from, treat as unknown
	return UpdateTypeUnknown
}

// IsAllowed checks if the update type is allowed by the given level
func IsAllowed(updateType UpdateType, level AllowedLevel) bool {
	switch level {
	case PatchOnly:
		return updateType == UpdateTypePatch
	case MinorOrPatch:
		return updateType == UpdateTypePatch || updateType == UpdateTypeMinor
	case AllUpdates:
		return true
	default:
		return false
	}
}
