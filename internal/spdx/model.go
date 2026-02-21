package spdx

import (
	"encoding/json"
	"errors"
	"sort"
)

var (
	ErrInvalidIndex = errors.New("invalid SPDX index payload")
)

type LicenseIndexEntry struct {
	LicenseID  string `json:"licenseId"`
	Name       string `json:"name"`
	Reference  string `json:"reference,omitempty"`
	Deprecated bool   `json:"isDeprecatedLicenseId,omitempty"`
}

type LicenseIndex struct {
	Licenses []LicenseIndexEntry `json:"licenses"`
}

type LicenseDocument struct {
	LicenseID      string   `json:"licenseId"`
	Name           string   `json:"name"`
	LicenseText    string   `json:"licenseText"`
	StandardHeader string   `json:"standardLicenseHeader,omitempty"`
	SeeAlso        []string `json:"seeAlso,omitempty"`
}

func ParseLicenseIndex(raw []byte) (LicenseIndex, error) {
	var index LicenseIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return LicenseIndex{}, err
	}
	if len(index.Licenses) == 0 {
		return LicenseIndex{}, ErrInvalidIndex
	}
	return index, nil
}

func ParseLicenseDocument(raw []byte) (LicenseDocument, error) {
	var detail LicenseDocument
	if err := json.Unmarshal(raw, &detail); err != nil {
		return LicenseDocument{}, err
	}
	if detail.LicenseID == "" || detail.LicenseText == "" {
		return LicenseDocument{}, ErrSourceUnavailable
	}
	return detail, nil
}

func ExtractSortedIDs(index LicenseIndex) []string {
	ids := make([]string, 0, len(index.Licenses))
	for _, item := range index.Licenses {
		if item.LicenseID == "" {
			continue
		}
		ids = append(ids, item.LicenseID)
	}
	sort.Strings(ids)
	return ids
}
