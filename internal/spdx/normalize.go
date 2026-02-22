package spdx

import (
	"errors"
	"strings"
)

var (
	ErrUnknownID = errors.New("unknown SPDX license ID")
)

func NormalizeID(raw string) string {
	return strings.TrimSpace(raw)
}

func IDsEqual(input string, canonical string) bool {
	return strings.EqualFold(NormalizeID(input), NormalizeID(canonical))
}

func ResolveCanonicalFromIndex(index LicenseIndex, rawID string) (string, error) {
	for _, item := range index.Licenses {
		if IDsEqual(rawID, item.LicenseID) {
			return item.LicenseID, nil
		}
	}
	return "", ErrUnknownID
}
