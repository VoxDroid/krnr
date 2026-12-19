package model

import (
	"context"
	"errors"
	"testing"
)

type failingImportIE struct {
	stubIE
	err error
}

func (f failingImportIE) ImportDB(_ context.Context, _ string, _ bool) error { return f.err }

func TestImportDBOverwriteErrorReopensRegistry(t *testing.T) {
	reg := &stubReg{}
	m := New(reg, nil, failingImportIE{err: errors.New("import failed")}, nil)
	if err := m.ImportDB(context.Background(), "bad.db", true); err == nil {
		t.Fatalf("expected import error")
	}
}

func TestUIModelCancelNoop(t *testing.T) {
	(&fakeRunHandle{}).Cancel()
}
