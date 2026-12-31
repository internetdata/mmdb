// Modifications copyright (C) 2025 InternetData
// This file has been modified from its original Apache-licensed version.
package lib

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/oschwald/maxminddb-golang/v2"
	"github.com/spf13/pflag"
)

// CmdExportFlags are flags expected by CmdExport.
type CmdExportFlags struct {
	Help     bool
	CidrOnly bool
	NoHdr    bool
	Format   string
	Out      string
}

// Init initializes the common flags available to CmdExport with sensible
// defaults.
//
// pflag.Parse() must be called to actually use the final flag values.
func (f *CmdExportFlags) Init() {
	_h := "see description in --help"
	pflag.BoolVarP(
		&f.Help,
		"help", "h", false,
		"show help.",
	)
	pflag.BoolVar(
		&f.CidrOnly,
		"cidr-only", false,
		_h,
	)
	pflag.BoolVar(
		&f.NoHdr,
		"no-header", false,
		_h,
	)
	pflag.StringVarP(
		&f.Format,
		"format", "f", "",
		_h,
	)
	pflag.StringVarP(
		&f.Out,
		"out", "o", "",
		_h,
	)
}

func CmdExport(f CmdExportFlags, args []string, printHelp func()) error {
	// help?
	if f.Help || (pflag.NArg() == 1 && pflag.NFlag() == 0) {
		printHelp()
		return nil
	}

	// validate input file.
	if len(args) == 0 {
		return errors.New("input mmdb file required as first argument")
	}

	writeFile := f.Out != "" || len(args) >= 2
	if f.Out == "" && writeFile {
		f.Out = args[1]
	}

	// infer format from extension if not specified.
	if f.Format == "" {
		if strings.HasSuffix(f.Out, ".csv") {
			f.Format = "csv"
		} else if strings.HasSuffix(f.Out, ".tsv") {
			f.Format = "tsv"
		} else if strings.HasSuffix(f.Out, ".json") {
			f.Format = "json"
		} else {
			f.Format = "csv"
		}
	}
	switch f.Format {
	case "csv", "tsv", "json":
	default:
		return errors.New("format must be \"csv\" or \"tsv\" or \"json\"")
	}

	// Open the input before creating or truncating an output file.
	db, err := maxminddb.Open(args[0])
	if err != nil {
		return fmt.Errorf("couldn't open mmdb file: %w", err)
	}
	defer db.Close()

	outFile := os.Stdout
	if writeFile {
		inStat, err := os.Stat(args[0])
		if err != nil {
			return fmt.Errorf("couldn't stat mmdb file: %w", err)
		}
		if outStat, err := os.Stat(f.Out); err == nil && os.SameFile(inStat, outStat) {
			return errors.New("output must be a different file than the input")
		}
		outFile, err = os.Create(f.Out)
		if err != nil {
			return fmt.Errorf("could not create %v: %w", f.Out, err)
		}
		defer outFile.Close()
	}

	var exp exporter
	switch f.Format {
	case "csv":
		exp = newCSVExporter(outFile, f.NoHdr, f.CidrOnly)
	case "tsv":
		exp = newTSVExporter(outFile, f.NoHdr, f.CidrOnly)
	case "json":
		exp = newJSONExporter(outFile)
	}

	return exportNetworks(db, exp)
}
