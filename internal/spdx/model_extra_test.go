package spdx

import "testing"

func TestParseLicenseDocumentRejectsInvalidPayloads(t *testing.T) {
	_, err := ParseLicenseDocument([]byte(`{"licenseId":"MIT","licenseText":""}`))
	if err == nil {
		t.Fatalf("expected error for empty license text")
	}

	_, err = ParseLicenseDocument([]byte(`not-json`))
	if err == nil {
		t.Fatalf("expected json parse error")
	}
}
