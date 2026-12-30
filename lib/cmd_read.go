// Modifications copyright (C) 2025 InternetData
// This file has been modified from its original Apache-licensed version.
package lib

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"

	iputil "github.com/mslmio/libgo-iputil"

	"github.com/fatih/color"
	"github.com/oschwald/maxminddb-golang/v2"
	"github.com/spf13/pflag"
)

var predictReadFmts = []string{
	"json",
	"json-compact",
	"json-pretty",
	"tsv",
	"csv",
}

// readCacheCap bounds the records read keeps; at the cap it starts over.
var readCacheCap = 1 << 16

// ErrNoAnswer is CmdRead's error, with ExitStatus set, when it read everything
// and something it was given had no answer.
var ErrNoAnswer = errors.New("no answer for an address")

// CmdReadFlags are flags expected by CmdRead.
type CmdReadFlags struct {
	Help       bool
	NoColor    bool
	NoHdr      bool
	Format     string
	ExitStatus bool
}

// Init initializes the common flags available to CmdRead with sensible
// defaults.
//
// pflag.Parse() must be called to actually use the final flag values.
func (f *CmdReadFlags) Init() {
	_h := "see description in --help"
	pflag.BoolVarP(
		&f.Help,
		"help", "h", false,
		"show help.",
	)
	pflag.BoolVar(
		&f.NoColor,
		"nocolor", false,
		_h,
	)
	pflag.BoolVar(
		&f.NoHdr,
		"no-header", false,
		_h,
	)
	pflag.StringVarP(
		&f.Format,
		"format", "f", "json",
		_h,
	)
	pflag.BoolVar(
		&f.ExitStatus,
		"exit-status", false,
		_h,
	)
}

func CmdRead(f CmdReadFlags, args []string, printHelp func()) error {
	if f.NoColor {
		color.NoColor = true
	}

	// help? with no argument there is no mmdb file to read, whatever the flags.
	if f.Help || len(args) == 0 {
		printHelp()
		return nil
	}

	// validate format.
	if f.Format == "json" {
		f.Format = "json-compact"
	}
	validFormat := false
	for _, format := range predictReadFmts {
		if f.Format == format {
			validFormat = true
			break
		}
	}
	if !validFormat {
		return fmt.Errorf("format must be one of %v", predictReadFmts)
	}

	// last arg must be mmdb file; open it.
	mmdbFileArg := args[len(args)-1]
	db, err := maxminddb.Open(mmdbFileArg)
	if err != nil {
		return fmt.Errorf("couldn't open mmdb file %v: %w", mmdbFileArg, err)
	}
	defer db.Close()

	requiresHdr := f.Format == "csv" || f.Format == "tsv"
	haveHdr := false
	var hdrKeys []string
	var wr writer
	if f.Format == "csv" {
		csvwr := csv.NewWriter(os.Stdout)
		wr = csvwr
	} else if f.Format == "tsv" {
		tsvwr := NewTsvWriter(os.Stdout)
		wr = tsvwr
	}

	cache := make(map[uintptr]readRecord)
	var row []string
	var line []byte
	var pretty bytes.Buffer

	// With an address or a file given, standard input is read only at a "-": a
	// pipe the caller leaves open would otherwise hang read before it answers.
	input := iputil.ListOpts
	input.DashStdin = true
	inputs := slices.Clone(args[:len(args)-1])
	noAnswer := false
	unprinted := false
	var failed error
	for i, arg := range inputs {
		// A pipe is no file to iputil, which would pass over its name in silence.
		if arg == "/dev/stdin" {
			inputs[i] = "-"
		} else if arg != "-" && !readable(arg) {
			noAnswer = true
			fmt.Fprintf(os.Stderr, "err: %s is no address, range, CIDR or file\n", arg)
		}
	}

	// Streamed rather than collected into a slice first: the arguments accepted
	// here include CIDRs, and `mmdb read 0.0.0.0/0 db.mmdb` would otherwise try
	// to hold 4.3 billion addresses before looking up the first one.
	err = iputil.WalkAddrs(inputs, input, func(addr netip.Addr) error {
		var rec readRecord
		result := db.Lookup(addr.Unmap())
		if result.Found() {
			rec = cachedReadRecord(cache, result, requiresHdr)
		} else {
			rec.err = result.Err()
		}
		if !rec.found {
			noAnswer = true
			var invalid maxminddb.InvalidDatabaseError
			// Any other error on an address with no record is only the file lacking it,
			// as an IPv4 file lacks every IPv6 address.
			if failed == nil && (errors.As(rec.err, &invalid) || (result.Found() && rec.err != nil)) {
				failed = fmt.Errorf("couldn't read data for %s: %w", addr, rec.err)
			}
			if !requiresHdr {
				fmt.Fprintf(os.Stderr,
					"err: couldn't get data for %s\n",
					addr.String(),
				)
			}
			return nil
		}

		// The first record found names the columns, with or without the header line.
		if requiresHdr && !haveHdr {
			haveHdr = true
			hdrKeys = rec.keys
			if !f.NoHdr {
				hdr := append([]string{"ip"}, hdrKeys...)
				if err := wr.Write(hdr); err != nil {
					return fmt.Errorf(
						"failed to write header %v: %w",
						hdr, err,
					)
				}
			}
		}

		if requiresHdr {
			if cols := unprintableColumns(hdrKeys, rec.unprintable); len(cols) > 0 {
				fmt.Fprintf(os.Stderr,
					"err: couldn't print %s for %s\n",
					strings.Join(cols, ", "), addr.String(),
				)
				unprinted = true
			}
			row = appendInHeaderOrder(append(row[:0], addr.String()), hdrKeys, rec)
			if err := wr.Write(row); err != nil {
				return fmt.Errorf("failed to write line %v: %w", row, err)
			}
			return nil
		}

		if rec.err == nil {
			line = append(line[:0], rec.json.line[:rec.json.cut]...)
			line = addr.AppendTo(line)
			line = append(line, rec.json.line[rec.json.cut:]...)
		}
		if rec.err == nil && f.Format == "json-pretty" {
			pretty.Reset()
			rec.err = json.Indent(&pretty, line, "", "  ")
			line = append(line[:0], pretty.Bytes()...)
		}
		if rec.err != nil {
			if failed == nil {
				failed = fmt.Errorf("couldn't print data for %s: %w", addr, rec.err)
			}
			fmt.Fprintf(os.Stderr,
				"err: couldn't print data for %s\n",
				addr.String(),
			)
			return nil
		}
		// One write per line, so a pipeline reading it gets each line as it is looked up.
		line = append(line, '\n')
		os.Stdout.Write(line)
		return nil
	})
	if err != nil {
		return err
	}

	if wr != nil {
		wr.Flush()
		if err := wr.Error(); err != nil {
			return fmt.Errorf("writer had failure: %w", err)
		}
	}

	// A damaged file, or a record read can't show, is an error, never an address it lacks.
	if f.ExitStatus && failed != nil {
		return failed
	}
	if f.ExitStatus && unprinted {
		return ErrPrinted
	}
	if f.ExitStatus && noAnswer {
		return ErrNoAnswer
	}
	return nil
}

// readable reports whether an argument is an address, a range, a CIDR or a list
// file. iputil passes over any other in silence.
func readable(arg string) bool {
	switch iputil.Classify(arg).Kind {
	case iputil.KindAddr, iputil.KindRange, iputil.KindPrefix:
		return true
	case iputil.KindUnknown:
		return iputil.FileExists(arg)
	}
	return false
}

// readRecord is what read prints for one record, kept by its offset in the data
// section, since a long list of addresses shares far fewer records.
type readRecord struct {
	found       bool
	keys        []string
	vals        []string
	unprintable []string
	json        jsonRecord
	err         error
}

func cachedReadRecord(cache map[uintptr]readRecord, result maxminddb.Result, flat bool) readRecord {
	offset := result.Offset()
	if rec, ok := cache[offset]; ok {
		return rec
	}
	rec := newReadRecord(result, flat)
	if len(cache) >= readCacheCap {
		clear(cache)
	}
	cache[offset] = rec
	return rec
}

// newReadRecord renders a record as CSV and TSV columns when flat, and as JSON
// cut where "ip" sorts otherwise: the address looked up replaces any "ip" of its own.
func newReadRecord(result maxminddb.Result, flat bool) readRecord {
	record := make(map[string]any)
	if err := result.Decode(&record); err != nil || len(record) == 0 {
		return readRecord{err: err}
	}
	if flat {
		rec := flattenRecord(record)
		keys, vals := sortedMapKeysAndVals(rec.vals)
		return readRecord{found: true, keys: keys, vals: vals, unprintable: rec.unprintable}
	}
	encoded, err := encodeJSONRecord(record, "ip")
	return readRecord{found: true, json: encoded, err: err}
}

// appendInHeaderOrder appends rec's values under the header's keys, empty for a key rec lacks.
// read streams, so the first record found names the columns, and a key outside them is left out,
// as export leaves it. Both key lists are sorted.
func appendInHeaderOrder(row, hdrKeys []string, rec readRecord) []string {
	j := 0
	for _, k := range hdrKeys {
		for j < len(rec.keys) && rec.keys[j] < k {
			j++
		}
		if j < len(rec.keys) && rec.keys[j] == k {
			row = append(row, rec.vals[j])
		} else {
			row = append(row, "")
		}
	}
	return row
}
