package errors_test

import (
	"errors"
	"testing"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

func TestWrapPreservesKindAndCause(t *testing.T) {
	cause := errors.New("internal error detail")
	err := hypeerrors.Wrap(cause, hypeerrors.ErrReadConfig, "could not read config")

	if err.Error() != "could not read config" {
		t.Fatalf("unexpected display message %q", err.Error())
	}

	if !errors.Is(err, hypeerrors.ErrReadConfig) || !errors.Is(err, cause) {
		t.Fatal("the error must expose its kind and cause")
	}

	if errors.Is(err, hypeerrors.ErrWriteConfig) {
		t.Fatal("the error matched an unrelated kind")
	}

	var classified *hypeerrors.Error

	if !errors.As(err, &classified) || classified.Kind != hypeerrors.ErrReadConfig {
		t.Fatal("could not extract the classified error")
	}

	if hypeerrors.Wrap(nil, hypeerrors.ErrReadConfig, "") != nil {
		t.Fatal("wrapping a nil cause must return nil")
	}
}
