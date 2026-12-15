package engine

import (
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
)

// maxFixRounds bounds the rounds of fix: fixing one error can reveal the
// next (the type pass sees more once a syntax error is gone), but a round
// that changes nothing ends the loop.
const maxFixRounds = 8

type FixInput struct {
	File   string   `json:"file,omitempty"`
	Codes  []string `json:"codes,omitempty"`
	Path   string   `json:"path,omitempty"`
	DryRun bool     `json:"dryRun,omitempty"`
	IfHash string   `json:"ifHash,omitempty"`
}

// AppliedFix is one diagnostic fix that was applied.
type AppliedFix struct {
	Round   int    `json:"round"`
	Code    string `json:"code"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

// FixResult is a mutation result that also lists the fixes. When errors
// remain nothing is written; Source is then the file with the fixes applied,
// to continue from.
type FixResult struct {
	MutationResult
	Fixes []AppliedFix `json:"fixes"`
}

func (r *FixResult) Text() string {
	var b strings.Builder
	for _, f := range r.Fixes {
		b.WriteString("fixed " + f.Code)
		if f.Path != "" {
			b.WriteString(" " + f.Path)
		}
		b.WriteString("  " + f.Message + "\n")
	}
	if len(r.Fixes) == 0 {
		b.WriteString("no fix to apply\n")
	}
	return b.String() + r.MutationResult.Text()
}

func fixOp() Op {
	return newOp("fix", "Apply the machine-applicable fixes of the file's diagnostics (their fix edits), in rounds until none is left, and write the file if no error remains. Every applied fix is listed. If errors remain nothing is written and the result carries the partly fixed source. codes and path limit which diagnostics are fixed.",
		true, fixInputSchema, fixOutputSchema,
		func(p *Project, in *FixInput) (Result, *Error) {
			u, e := p.load(in.File)
			if e != nil {
				return nil, e
			}
			if in.IfHash != "" && in.IfHash != u.Hash {
				return nil, errStale(u.Hash)
			}
			want := map[string]bool{}
			for _, c := range in.Codes {
				want[c] = true
			}
			text := u.Source
			cur := u
			fixes := []AppliedFix{}
			for round := 1; round <= maxFixRounds; round++ {
				next, applied := applyFixes(text, cur.Diags, want, in.Path, round)
				if len(applied) == 0 || string(next) == string(text) {
					break
				}
				fixes = append(fixes, applied...)
				text = next
				cur = analyze(u.Path, text)
			}

			var res Result
			if cur.Blocked {
				// the text still does not parse: nothing can be printed
				r := rejected(u.Path, u.Hash, cur.Diags, "result")
				r.Source = string(text)
				res = r
			} else {
				out := canonical(cur.Tree)
				var err *Error
				res, err = p.finish(u.Abs, u.Path, u.Hash, out, in.DryRun, "")
				if err != nil {
					return nil, err
				}
				if m := res.(*MutationResult); !m.OK {
					m.Source = string(out) // to continue from
				}
			}
			m := res.(*MutationResult)
			return &FixResult{MutationResult: *m, Fixes: fixes}, nil
		})
}

// applyFixes applies the fixes of ds that have edits and match the filters
// to text. Fixes whose edits overlap an already chosen fix wait for the next
// round. It returns the new text and what it applied.
func applyFixes(text []byte, ds []diag.Diagnostic, codes map[string]bool, pathFilter string, round int) ([]byte, []AppliedFix) {
	type cand struct {
		d     diag.Diagnostic
		start int
		end   int
	}
	var cands []cand
	for _, d := range ds {
		if d.Fix == nil || len(d.Fix.Edits) == 0 {
			continue
		}
		if len(codes) > 0 && !codes[d.Code] {
			continue
		}
		if pathFilter != "" && d.Path != pathFilter && !strings.HasPrefix(d.Path, pathFilter+"/") {
			continue
		}
		lo, hi := d.Fix.Edits[0].Start, d.Fix.Edits[0].End
		valid := true
		for _, e := range d.Fix.Edits {
			valid = valid && e.Start >= 0 && e.Start <= e.End && e.End <= len(text)
			if e.Start < lo {
				lo = e.Start
			}
			if e.End > hi {
				hi = e.End
			}
		}
		if valid {
			cands = append(cands, cand{d, lo, hi})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].start < cands[j].start })

	var chosen []cand
	last := -1
	for _, c := range cands {
		if c.start < last || (len(chosen) > 0 && c.start == chosen[len(chosen)-1].start) {
			continue // overlaps the previous fix, or inserts at the same place: next round
		}
		chosen = append(chosen, c)
		if c.end > last {
			last = c.end
		}
	}
	var edits []diag.Edit
	var applied []AppliedFix
	for _, c := range chosen {
		edits = append(edits, c.d.Fix.Edits...)
		msg := c.d.Fix.Message
		if msg == "" {
			msg = c.d.Fix.Kind + " " + c.d.Fix.Suggestion
		}
		applied = append(applied, AppliedFix{Round: round, Code: c.d.Code, Path: c.d.Path, Message: msg})
	}
	// apply from the end so that earlier offsets stay valid
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Start > edits[j].Start })
	out := append([]byte(nil), text...)
	prev := len(out) + 1
	for _, e := range edits {
		if e.End > prev { // edits of different fixes never overlap; guard a fix's own
			continue
		}
		out = append(out[:e.Start], append([]byte(e.Text), out[e.End:]...)...)
		prev = e.Start
	}
	return out, applied
}
