// SPDX-License-Identifier: MIT

package portfolio

import (
	"errors"
	"fmt"
	"log/slog"
)

// A contract is known by its policy number, which is personal data. Whatever way a
// Contract is printed, logged or serialized by accident, the key stays out. Whoever
// needs it asks for Key. The records are redacted by the gdv package itself.

var errNotSerializable = errors.New("portfolio: a package, transaction, contract or key holds personal data and cannot be serialized; read the key and records you need")

const (
	redactedKey         = "portfolio.Key{redacted}"
	redactedContract    = "portfolio.Contract{redacted}"
	redactedTransaction = "portfolio.Transaction{redacted}"
	redactedPackage     = "portfolio.Package{redacted}"
)

// LogValue implements slog.LogValuer.
func (x Transaction) LogValue() slog.Value { return slog.StringValue(redactedTransaction) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the transaction: silently writing "{}" would hide a mistake.
func (x Transaction) MarshalText() ([]byte, error) { return nil, errNotSerializable }

// LogValue implements slog.LogValuer.
func (p Package) LogValue() slog.Value { return slog.StringValue(redactedPackage) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the package: silently writing "{}" would hide a mistake.
func (p Package) MarshalText() ([]byte, error) { return nil, errNotSerializable }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (x Transaction) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedTransaction) }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (p Package) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedPackage) }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (c Contract) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedContract) }

// LogValue implements slog.LogValuer.
func (c Contract) LogValue() slog.Value { return slog.StringValue(redactedContract) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the contract: silently writing "{}" would hide a mistake.
func (c Contract) MarshalText() ([]byte, error) { return nil, errNotSerializable }

// Format implements fmt.Formatter: every verb prints the same placeholder.
func (k Key) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, redactedKey) }

// LogValue implements slog.LogValuer.
func (k Key) LogValue() slog.Value { return slog.StringValue(redactedKey) }

// MarshalText always fails, so no encoder that honors it (encoding/json, xml) can
// write the key, as a value or as a map key: silently writing it would leak the policy number.
func (k Key) MarshalText() ([]byte, error) { return nil, errNotSerializable }
