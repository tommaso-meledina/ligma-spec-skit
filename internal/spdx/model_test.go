package spdx

import (
	"testing"
)

func TestParseLicenseIndex(t *testing.T) {
	raw := []byte(`{"licenses":[{"licenseId":"MIT","name":"MIT License"},{"licenseId":"Apache-2.0","name":"Apache 2.0"}]}`)
	index, err := ParseLicenseIndex(raw)
	if err != nil {
		t.Fatalf("ParseLicenseIndex() error = %v", err)
	}
	if len(index.Licenses) != 2 {
		t.Fatalf("expected 2 licenses, got %d", len(index.Licenses))
	}
}

func TestParseLicenseIndexRejectsEmpty(t *testing.T) {
	_, err := ParseLicenseIndex([]byte(`{"licenses":[]}`))
	if err == nil {
		t.Fatalf("expected error for empty index")
	}
}

func TestParseLicenseDocument(t *testing.T) {
	raw := []byte(`{"licenseId":"MIT","name":"MIT License","licenseText":"Permission is hereby granted..."}`)
	doc, err := ParseLicenseDocument(raw)
	if err != nil {
		t.Fatalf("ParseLicenseDocument() error = %v", err)
	}
	if doc.LicenseID != "MIT" {
		t.Fatalf("expected MIT, got %q", doc.LicenseID)
	}
}

func TestNormalizeAndResolveID(t *testing.T) {
	index := LicenseIndex{
		Licenses: []LicenseIndexEntry{
			{LicenseID: "MIT"},
			{LicenseID: "Apache-2.0"},
		},
	}
	if !IDsEqual("mit", "MIT") {
		t.Fatalf("expected case-insensitive equality")
	}
	id, err := ResolveCanonicalFromIndex(index, "  apache-2.0 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "Apache-2.0" {
		t.Fatalf("expected canonical id Apache-2.0, got %q", id)
	}
}

func TestResolveCanonicalFromIndexUnknown(t *testing.T) {
	index := LicenseIndex{Licenses: []LicenseIndexEntry{{LicenseID: "MIT"}}}
	_, err := ResolveCanonicalFromIndex(index, "NOPE")
	if err == nil {
		t.Fatalf("expected unknown-id error")
	}
}

func TestExtractSortedIDs(t *testing.T) {
	index := LicenseIndex{
		Licenses: []LicenseIndexEntry{
			{LicenseID: "Zlib"},
			{LicenseID: "MIT"},
			{LicenseID: "Apache-2.0"},
		},
	}
	ids := ExtractSortedIDs(index)
	want := []string{"Apache-2.0", "MIT", "Zlib"}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids[%d] = %q, want %q", i, ids[i], want[i])
		}
	}
}
