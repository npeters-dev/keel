package engine

import (
	"encoding/json"
	"os"
	"time"
)

type traceInfo struct {
	File       string
	OK         bool
	Applied    bool
	Codes      []string
	HashBefore string
	HashAfter  string
}

type traceLine struct {
	TS         string   `json:"ts"`
	Op         string   `json:"op"`
	File       string   `json:"file"`
	OK         bool     `json:"ok"`
	Applied    bool     `json:"applied"`
	Codes      []string `json:"codes"`
	HashBefore string   `json:"hashBefore"`
	HashAfter  string   `json:"hashAfter"`
	MS         int64    `json:"ms"`
	ErrorCode  string   `json:"errorCode"`
}

// trace appends one line for a completed op. It never records source text,
// and a failure to write the trace never fails the op.
func (p *Project) trace(op, inFile string, start time.Time, res Result, e *Error) {
	if p.opts.TracePath == "" {
		return
	}
	l := traceLine{TS: start.UTC().Format(time.RFC3339Nano), Op: op, File: inFile, Codes: []string{},
		MS: time.Since(start).Milliseconds()}
	if e != nil {
		l.ErrorCode = e.Code
	} else if res != nil {
		ti := res.traceInfo()
		if ti.File != "" {
			l.File = ti.File
		}
		l.OK, l.Applied, l.HashBefore, l.HashAfter = ti.OK, ti.Applied, ti.HashBefore, ti.HashAfter
		if ti.Codes != nil {
			l.Codes = ti.Codes
		}
	}
	line, err := json.Marshal(l)
	if err != nil {
		return
	}
	f, err := os.OpenFile(p.opts.TracePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}
