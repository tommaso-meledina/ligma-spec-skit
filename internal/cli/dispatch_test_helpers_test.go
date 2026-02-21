package cli

import (
	"context"
	"errors"

	"ligma/internal/spdx"
)

type fakeSPDX struct {
	index       spdx.LicenseIndex
	indexErr    error
	resolveID   string
	resolveErr  error
	detail      spdx.LicenseDocument
	detailErr   error
	lastRawID   string
	lastCanonID string
}

func (f *fakeSPDX) FetchIndex(context.Context) (spdx.LicenseIndex, error) {
	return f.index, f.indexErr
}

func (f *fakeSPDX) ResolveCanonicalID(_ context.Context, rawID string) (string, error) {
	f.lastRawID = rawID
	return f.resolveID, f.resolveErr
}

func (f *fakeSPDX) FetchDetail(_ context.Context, canonicalID string) (spdx.LicenseDocument, error) {
	f.lastCanonID = canonicalID
	return f.detail, f.detailErr
}

type fakeWriter struct {
	path       string
	err        error
	lastDir    string
	lastID     string
	lastOutput string
}

func (f *fakeWriter) WriteLicenseText(dirArg string, canonicalID string, text string) (string, error) {
	f.lastDir = dirArg
	f.lastID = canonicalID
	f.lastOutput = text
	if f.err != nil {
		return "", f.err
	}
	return f.path, nil
}

func newHappyDispatcher() (*Dispatcher, *fakeSPDX, *fakeWriter) {
	spdxStub := &fakeSPDX{
		index: spdx.LicenseIndex{
			Licenses: []spdx.LicenseIndexEntry{{LicenseID: "MIT"}, {LicenseID: "Apache-2.0"}},
		},
		resolveID: "MIT",
		detail: spdx.LicenseDocument{
			LicenseID:   "MIT",
			LicenseText: "Permission is hereby granted...",
		},
	}
	writerStub := &fakeWriter{path: "/tmp/LICENSE"}
	return NewDispatcher(spdxStub, writerStub), spdxStub, writerStub
}

var errSource = errors.New("source down")
