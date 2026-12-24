// Modifications copyright (C) 2025 InternetData
// This file has been modified from its original Apache-licensed version.
package main

import (
	"fmt"

	mmdbLib "github.com/internetdata/mmdb/lib"

	complete "github.com/mslmio/libgo-complete"
	"github.com/mslmio/libgo-complete/predict"

	"github.com/spf13/pflag"
)

var predictReadFmts = []string{
	"json",
	"json-compact",
	"json-pretty",
	"tsv",
	"csv",
}

var completionsRead = &complete.Command{
	Flags: map[string]complete.Predictor{
		"--nocolor":     predict.Nothing,
		"-h":            predict.Nothing,
		"--help":        predict.Nothing,
		"-f":            predict.Set(predictReadFmts),
		"--format":      predict.Set(predictReadFmts),
		"--no-header":   predict.Nothing,
		"--exit-status": predict.Nothing,
	},
}

func printHelpRead() {
	fmt.Printf(
		`Usage: %s read [<opts>] <ip | ip-range | cidr | filepath | -> <mmdb>

Description:
  Look up addresses in an mmdb file. With none on the command line, they are
  read from standard input. With any, standard input is read only where one of
  them is "-".

Options:
  General:
    --nocolor
      disable colored output.
    --help, -h
      show help.
    --exit-status
      exit 3, once everything is looked up, if the mmdb file had no answer for
      an address, or if an argument is no address, range, CIDR or file.
      default: false, which exits 0.

  Format:
    -f <format>, --format <format>
      the output format.
      can be "json", "json-compact", "json-pretty", "tsv" or "csv".
      note that "json" is short for "json-compact".
      default: json.
    --no-header
      don't output the header for formats that include one, like CSV/TSV.
      default: false.
`, progBase)
}

func cmdRead() error {
	f := mmdbLib.CmdReadFlags{}
	f.Init()
	parseFlags("read")

	return mmdbLib.CmdRead(f, pflag.Args()[1:], printHelpRead)
}
