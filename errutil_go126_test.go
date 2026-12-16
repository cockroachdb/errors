//go:build go1.26

package errors_test

import (
	"io/fs"
	"testing"

	"github.com/cockroachdb/errors"
)

func TestAsType(t *testing.T) {
	first := &fs.PathError{Op: "open", Path: "first.txt", Err: fs.ErrNotExist}
	second := &fs.PathError{Op: "open", Path: "second.txt", Err: fs.ErrPermission}
	tests := []struct {
		name string
		err  error
		want *fs.PathError
	}{
		{name: "nil"},
		{name: "no match", err: errors.New("other")},
		{name: "direct", err: first, want: first},
		{name: "wrapped", err: errors.Wrap(first, "read"), want: first},
		{name: "joined", err: errors.Join(errors.New("other"), errors.Wrap(first, "read"), second), want: first},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := errors.AsType[*fs.PathError](test.err)
			if got != test.want || ok != (test.want != nil) {
				t.Errorf("AsType() = (%v, %t), want (%v, %t)", got, ok, test.want, test.want != nil)
			}
		})
	}
}
