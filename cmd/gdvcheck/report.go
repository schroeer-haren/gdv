// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/check"
)

// ruleKey identifies the findings the summary counts together: a rule can have two severities (RecordUnknown).
type ruleKey struct {
	rule check.Rule
	sev  check.Severity
}

// report prints the findings as they come and counts them all.
type report struct {
	o     options
	out   io.Writer
	file  string
	files int
	// unreadable counts the files that could not be opened or read to the end.
	unreadable int
	counts     [check.Error + 1]int
	rules      map[ruleKey]*ruleCount
	// printed counts the findings of a rule printed for the file that is open, for the cap.
	printed map[check.Rule]int
}

type ruleCount struct{ count, shown int }

func newReport(o options, out io.Writer) *report {
	return &report{o: o, out: out, rules: map[ruleKey]*ruleCount{}}
}

func (r *report) startFile(name string) {
	r.file, r.printed = name, map[check.Rule]int{}
}

// add counts a finding and prints it unless it is hidden (an info without -info, or over the cap).
func (r *report) add(f check.Finding) error {
	r.counts[f.Severity]++
	rc := r.rules[ruleKey{f.Rule, f.Severity}]
	if rc == nil {
		rc = &ruleCount{}
		r.rules[ruleKey{f.Rule, f.Severity}] = rc
	}
	rc.count++
	if f.Severity == check.Info && !r.o.info {
		return nil
	}
	if !r.o.all && r.printed[f.Rule] >= maxPerRule {
		return nil
	}
	r.printed[f.Rule]++
	rc.shown++
	if r.o.json {
		return r.writeJSON(f)
	}
	_, err := fmt.Fprintln(r.out, r.text(f))
	return err
}

// text is one finding as a line: where, how bad, what, and the part of the layout it is about.
func (r *report) text(f check.Finding) string {
	var b strings.Builder
	b.WriteString(r.file)
	if f.Line > 0 {
		fmt.Fprintf(&b, ":%d", f.Line)
	}
	fmt.Fprintf(&b, ": %s %s", f.Severity, f.Rule)
	if f.RecordType != "" {
		b.WriteString(" " + f.RecordType)
	}
	if f.Part != "" {
		b.WriteString(" part " + f.Part)
	}
	if f.Field.Pos > 0 {
		fmt.Fprintf(&b, " field %q pos %d len %d", f.Field.Name, f.Field.Pos, f.Field.Len)
	}
	if f.Guessed {
		b.WriteString(" (layout guessed)")
	}
	return b.String()
}

// jsonFinding is a finding on a line of the JSON output. It holds what the finding holds: no content.
type jsonFinding struct {
	File       string `json:"file"`
	Line       int    `json:"line"`
	Severity   string `json:"severity"`
	Rule       string `json:"rule"`
	RecordType string `json:"recordType,omitempty"`
	Part       string `json:"part,omitempty"`
	Field      string `json:"field,omitempty"`
	Pos        int    `json:"pos,omitempty"`
	Len        int    `json:"len,omitempty"`
	Guessed    bool   `json:"guessed"`
}

func (r *report) writeJSON(f check.Finding) error {
	return r.line(jsonFinding{
		File: r.file, Line: f.Line, Severity: f.Severity.String(), Rule: string(f.Rule), RecordType: f.RecordType, Part: f.Part,
		Field: f.Field.Name, Pos: f.Field.Pos, Len: f.Field.Len, Guessed: f.Guessed,
	})
}

func (r *report) line(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(r.out, "%s\n", b)
	return err
}

// rows returns the rules found, the worst severity first, then by name.
func (r *report) rows() []ruleKey {
	keys := make([]ruleKey, 0, len(r.rules))
	for k := range r.rules {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b ruleKey) int {
		if a.sev != b.sev {
			return int(b.sev) - int(a.sev)
		}
		return strings.Compare(string(a.rule), string(b.rule))
	})
	return keys
}

type jsonRule struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Count    int    `json:"count"`
	Shown    int    `json:"shown"`
}

type jsonSummary struct {
	Files      int        `json:"files"`
	Unreadable int        `json:"unreadable"`
	Findings   int        `json:"findings"`
	Errors     int        `json:"errors"`
	Warnings   int        `json:"warnings"`
	Infos      int        `json:"infos"`
	Rules      []jsonRule `json:"rules"`
}

// summary prints the counts of every finding, also of those not printed.
func (r *report) summary() error {
	total := r.counts[check.Error] + r.counts[check.Warning] + r.counts[check.Info]
	if r.o.json {
		s := jsonSummary{Files: r.files, Unreadable: r.unreadable, Findings: total, Errors: r.counts[check.Error], Warnings: r.counts[check.Warning], Infos: r.counts[check.Info], Rules: []jsonRule{}}
		for _, k := range r.rows() {
			s.Rules = append(s.Rules, jsonRule{string(k.rule), k.sev.String(), r.rules[k].count, r.rules[k].shown})
		}
		return r.line(map[string]jsonSummary{"summary": s})
	}
	unreadable := ""
	if r.unreadable > 0 {
		unreadable = fmt.Sprintf(", %d unreadable", r.unreadable)
	}
	if _, err := fmt.Fprintf(r.out, "summary: %d files%s, %d findings (%d errors, %d warnings, %d infos)\n",
		r.files, unreadable, total, r.counts[check.Error], r.counts[check.Warning], r.counts[check.Info]); err != nil {
		return err
	}
	for _, k := range r.rows() {
		rc := r.rules[k]
		note := ""
		switch {
		case rc.shown == rc.count:
		case rc.shown == 0 && k.sev == check.Info && !r.o.info:
			note = " (not shown, use -info)"
		default:
			note = fmt.Sprintf(" (%d shown, use -all)", rc.shown)
		}
		if _, err := fmt.Fprintf(r.out, "  %s %s %d%s\n", k.rule, k.sev, rc.count, note); err != nil {
			return err
		}
	}
	return nil
}
