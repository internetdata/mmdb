// Modifications copyright (C) 2025 InternetData
// This file has been modified from its original Apache-licensed version.
package lib

import (
	"fmt"
	"io"

	"github.com/oschwald/maxminddb-golang/v2"
)

// tsvExporter exports records in TSV format.
type tsvExporter struct {
	wr       *TsvWriter
	cache    map[uintptr]flatRecord
	hdrKeys  []string
	noHdr    bool
	cidrOnly bool
}

func newTSVExporter(w io.Writer, noHdr bool, cidrOnly bool) *tsvExporter {
	return &tsvExporter{
		wr:       NewTsvWriter(w),
		cache:    make(map[uintptr]flatRecord),
		noHdr:    noHdr,
		cidrOnly: cidrOnly,
	}
}

func (e *tsvExporter) WriteRecord(result maxminddb.Result) error {
	offset := result.Offset()
	prefix := result.Prefix()

	flat, ok := e.cache[offset]
	if !ok {
		record := make(map[string]any)
		if err := result.Decode(&record); err != nil {
			return fmt.Errorf("failed to decode record: %w", err)
		}
		flat = flattenRecord(record)
		e.cache[offset] = flat
	}

	// Write header on first record.
	if e.hdrKeys == nil {
		e.hdrKeys = sortedMapKeys(flat.vals)
		if !e.noHdr {
			hdr := append([]string{"range"}, e.hdrKeys...)
			if err := e.wr.Write(hdr); err != nil {
				return fmt.Errorf("failed to write header %v: %w", hdr, err)
			}
		}
	}
	warnUnprintable(prefix, e.hdrKeys, flat.unprintable)

	// Build values in header key order.
	vals := make([]string, len(e.hdrKeys))
	for i, k := range e.hdrKeys {
		vals[i] = flat.vals[k]
	}

	line := append([]string{rangeStr(prefix, e.cidrOnly)}, vals...)
	if err := e.wr.Write(line); err != nil {
		return fmt.Errorf("failed to write line %v: %w", line, err)
	}
	return nil
}

func (e *tsvExporter) Flush() error {
	e.wr.Flush()
	return e.wr.Error()
}
