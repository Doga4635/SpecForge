package specification

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"

	"go.yaml.in/yaml/v4"
)

// ImportDiagnostic describes one fatal import failure. Line and Column are
// one-based YAML marks (zero means unknown). JSON byte offsets start at zero
// and may equal input length. Sensitive keys require a separate lookup.
type ImportDiagnostic struct {
	Code, Message string
	Line, Column  int
	ByteOffset    int64
	HasByteOffset bool
}

type importError struct {
	cause      error
	diagnostic ImportDiagnostic
	pointer    string
	located    bool
}

func (e *importError) Error() string    { return e.diagnostic.Message }
func (e *importError) GoString() string { return e.Error() }
func (e *importError) Unwrap() error    { return e.cause }

// ImportFailure extracts a copy, including through wrapped errors.
// Cancellation and deadlines are operational outcomes without diagnostics.
func ImportFailure(err error) (ImportDiagnostic, bool) {
	var e *importError
	if errors.As(err, &e) {
		return e.diagnostic, true
	}
	return ImportDiagnostic{}, false
}

// SourcePointer returns an original RFC 6901 pointer for authorized inspection
// only. Never log it. ("", true) denotes the root. False means unavailable.
func SourcePointer(err error) (string, bool) {
	var e *importError
	if errors.As(err, &e) {
		return e.pointer, e.located
	}
	return "", false
}

func failure(err error, code string) *importError {
	return &importError{cause: err, diagnostic: ImportDiagnostic{Code: code, Message: err.Error()}}
}

func located(err error, code string, tokens ...string) error {
	e := failure(err, code)
	p, ok := boundedPointer(tokens)
	e.pointer, e.located = string(p), ok
	return e
}

func importResult(err error) error {
	if _, ok := err.(*importError); ok {
		return err
	}
	switch {
	case errors.Is(err, ErrLimit):
		return failure(err, "limit")
	case errors.Is(err, ErrEmpty):
		return failure(err, "empty")
	case errors.Is(err, ErrSyntax):
		return failure(err, "syntax")
	case errors.Is(err, ErrExternal):
		return failure(err, "external_reference")
	case errors.Is(err, ErrReference):
		return failure(err, "reference")
	default:
		return failure(err, "structure")
	}
}

// Only rescan rejected JSON. SkipValue alone accepts multiple documents.
func jsonFailure(data []byte) error {
	e := failure(ErrSyntax, "json_syntax")
	d := jsontext.NewDecoder(bytes.NewReader(data))
	err := d.SkipValue()
	offset := int64(-1)
	var syntax *jsontext.SyntacticError
	switch {
	case err == nil:
		tail := data[d.InputOffset():]
		offset = int64(len(data) - len(bytes.TrimLeft(tail, " \r\t\n")))
	case errors.Is(err, io.ErrUnexpectedEOF):
		offset = int64(len(data))
	case errors.As(err, &syntax):
		offset = syntax.ByteOffset
	}
	if offset >= 0 && offset <= int64(len(data)) {
		e.diagnostic.ByteOffset, e.diagnostic.HasByteOffset = offset, true
	}
	return e
}

func yamlFailure(line, column int) error {
	e := failure(ErrSyntax, "yaml_syntax")
	if line > 0 && line <= DefaultMaxBytes+1 && column >= 0 && column <= DefaultMaxBytes+1 {
		e.diagnostic.Line, e.diagnostic.Column = line, column
	}
	return e
}

func yamlLoadFailure(err error) error {
	var load *yaml.LoadError
	if errors.As(err, &load) {
		return yamlFailure(load.Mark.Line, load.Mark.Column)
	}
	return yamlFailure(0, 0)
}
