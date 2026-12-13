// SPDX-License-Identifier: MIT

package gdv

import (
	"errors"
	"fmt"
	"log/slog"
)

// Records, values and builders hold personal data. Whatever way they are printed, logged or
// serialized by accident, the content stays out: it is shown as "redacted".
// Whoever needs the content asks for it explicitly with Text or Raw.

var errNotSerializable = errors.New("gdv: records and values hold personal data and cannot be serialized; read the fields you need")

const (
	redactedValue  = "gdv.Value{redacted}"
	redactedRecord = "gdv.Record{redacted}"
	redactedBuild  = "gdv.RecordBuilder{redacted}"
)

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (v Value) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedValue) }

// LogValue implements slog.LogValuer.
func (v Value) LogValue() slog.Value { return slog.StringValue(redactedValue) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the value: silently writing "{}" would hide a mistake.
func (v Value) MarshalText() ([]byte, error) { return nil, errNotSerializable }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (r Record) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedRecord) }

// LogValue implements slog.LogValuer.
func (r Record) LogValue() slog.Value { return slog.StringValue(redactedRecord) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the record: silently writing "{}" would hide a mistake.
func (r Record) MarshalText() ([]byte, error) { return nil, errNotSerializable }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (b RecordBuilder) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedBuild) }

// LogValue implements slog.LogValuer.
func (b RecordBuilder) LogValue() slog.Value { return slog.StringValue(redactedBuild) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the builder: its bytes are what the caller set, and may be personal data.
func (b RecordBuilder) MarshalText() ([]byte, error) { return nil, errNotSerializable }
