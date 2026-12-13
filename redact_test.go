// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
)

const secret = "Zebrastreifen"

func secretRecord(t *testing.T) (*gdv.Record, gdv.Value) {
	t.Helper()
	r := readOne(t, miniCatalog(t), put("0100", map[int]string{256: "1", 44: secret}))
	v, err := r.FieldAt(44)
	if err != nil {
		t.Fatal(err)
	}
	return r, v
}

func TestFormattingNeverRevealsContent(t *testing.T) {
	t.Parallel()
	r, v := secretRecord(t)
	subjects := map[string]any{"Value": v, "*Record": r, "Record": *r, "*Value": &v}
	for name, subject := range subjects {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d"} {
			got := fmt.Sprintf(verb, subject)
			if strings.Contains(got, secret) || strings.Contains(got, fmt.Sprintf("%x", secret)) ||
				strings.Contains(got, "90 101 98") || strings.Contains(got, "Zebra") {
				t.Errorf("%s with %s reveals content: %q", name, verb, got)
			}
			if !strings.Contains(got, "redacted") {
				t.Errorf("%s with %s = %q, want it to say that it is redacted", name, verb, got)
			}
		}
	}
}

// fmt reads unexported struct fields by reflection and cannot call methods on them, so a
// Value in such a field must not hold the bytes itself.
func TestFormattingInsideUnexportedFieldsNeverRevealsContent(t *testing.T) {
	t.Parallel()
	r, v := secretRecord(t)
	type holder struct {
		v  gdv.Value
		r  *gdv.Record
		rv gdv.Record
		vs []gdv.Value
	}
	h := holder{v, r, *r, []gdv.Value{v}}
	outputs := []string{
		fmt.Sprintf("%v", h), fmt.Sprintf("%+v", h), fmt.Sprintf("%#v", h),
		fmt.Sprintf("%v", []holder{h}), fmt.Sprintf("%v", map[string]holder{"a": h}),
		fmt.Errorf("failed on %v: %w", h, errors.New("x")).Error(),
	}
	for _, got := range outputs {
		for _, leak := range []string{"Zebra", "90 101 98", "5a656272", fmt.Sprintf("%x", secret)} {
			if strings.Contains(got, leak) {
				t.Errorf("output %q reveals content (%q)", got, leak)
			}
		}
	}
}

func TestSlogNeverRevealsContent(t *testing.T) {
	t.Parallel()
	r, v := secretRecord(t)
	for name, h := range map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(h(&buf)).Info("read", "value", v, "record", r, "group", slog.GroupValue(slog.Any("inner", v)))
		out := buf.String()
		// LogValue is what makes the JSON handler print the placeholder; without it the
		// handler would meet MarshalJSON's error instead.
		if strings.Contains(out, "Zebra") || strings.Count(out, "gdv.Value{redacted}") != 2 || !strings.Contains(out, "gdv.Record{redacted}") {
			t.Errorf("%s handler: %q", name, out)
		}
	}
}

func TestSerializingIsAnError(t *testing.T) {
	t.Parallel()
	r, v := secretRecord(t)
	for name, subject := range map[string]any{
		"Value":      v,
		"*Value":     &v,
		"Record":     *r,
		"*Record":    r,
		"in a slice": []gdv.Value{v},
		"in a map":   map[string]*gdv.Record{"r": r},
		"in a struct": struct {
			Name string
			V    gdv.Value
		}{"x", v},
	} {
		for encoder, marshal := range map[string]func(any) ([]byte, error){"json": json.Marshal, "xml": xml.Marshal} {
			out, err := marshal(subject)
			if err == nil {
				t.Errorf("%s with %s gave %s, want an error", name, encoder, out)
				continue
			}
			if strings.Contains(err.Error(), "Zebra") {
				t.Errorf("%s with %s: error reveals content: %v", name, encoder, err)
			}
		}
	}
}
