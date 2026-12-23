package model

import "strings"

// Group labels for the two restricted buckets. They are published into
// separate directories and never mixed into the general configs.
const (
	GroupAdult = "成人"
	GroupR18   = "18+"
)

// IsAdultGroup reports whether a group is the explicit adult bucket.
func IsAdultGroup(group string) bool {
	return strings.TrimSpace(group) == GroupAdult
}

// IsR18Group reports whether a group is the 18+ restricted bucket.
func IsR18Group(group string) bool {
	return strings.TrimSpace(group) == GroupR18
}

// IsRestrictedGroup reports whether a group is published outside the general
// subscriptions (both 18+ and 成人 are restricted).
func IsRestrictedGroup(group string) bool {
	return IsAdultGroup(group) || IsR18Group(group)
}

// RestrictedRank orders restricted buckets when the same endpoint appears in
// several upstream lists. 18+ wins over 成人 so a dedicated 18+ interface keeps
// its own bucket, and a plain source loses to either restricted marker.
func RestrictedRank(group string) int {
	switch {
	case IsR18Group(group):
		return 2
	case IsAdultGroup(group):
		return 1
	default:
		return 0
	}
}
