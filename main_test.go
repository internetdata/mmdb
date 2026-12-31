package main

import (
	"bytes"
	"errors"
	"math"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maxmind/mmdbwriter/v2"
	"github.com/maxmind/mmdbwriter/v2/mmdbtype"
)

// TestMain runs main itself when a test re-runs this binary, so a test sees
// the exit status and output a caller of mmdb sees.
func TestMain(m *testing.M) {
	if os.Getenv("MMDB_TEST_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestReadWithNoFilePrintsHelp(t *testing.T) {
	for _, args := range [][]string{{"read", "--nocolor"}, {"read", "-f", "csv"}} {
		stdout, stderr, code := runMain(t, args...)
		if code != 0 || !strings.HasPrefix(stdout, "Usage: ") || stderr != "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want its help", args, code, stdout, stderr)
		}
	}
}

// TestHelpFlag pins that -h and --help print the command's own help, which
// completion's never did: it printed an empty flag list.
func TestHelpFlag(t *testing.T) {
	cmds := []string{"read", "import", "export", "diff", "verify", "metadata", "compress", "completion"}
	for _, cmd := range cmds {
		for _, flag := range []string{"-h", "--help"} {
			stdout, stderr, code := runMain(t, cmd, flag)
			want := " " + cmd + " [<opts>]"
			if code != 0 || !strings.HasPrefix(stdout, "Usage: ") || !strings.Contains(stdout, want) ||
				stderr != "" {
				t.Errorf("%s %s: exit %d, stdout %q, stderr %q; want its help", cmd, flag, code, stdout, stderr)
			}
		}
	}
}

func TestExportPreservesExistingFiles(t *testing.T) {
	const previous = "previous export\n"
	const exported = "range,country\n8.8.8.0/24,US\n"
	tests := []struct {
		name, input, format, wantError, wantOutput string
		outFlag                                    bool
	}{
		{"missing input", "missing.mmdb", "", "couldn't open mmdb file", previous, true},
		{"invalid database", "bad.mmdb", "", "couldn't open mmdb file", previous, false},
		{"invalid format", "source.mmdb", "xml", "format must be", previous, false},
		{"valid export", "source.mmdb", "", "", exported, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeRecords(t, dir, "source.mmdb", mmdbtype.Map{"country": mmdbtype.String("US")})
			writeFile(t, dir, "bad.mmdb", "not a database")
			out := writeFile(t, dir, "out.csv", previous)
			in := filepath.Join(dir, tc.input)
			args := []string{"export"}
			if tc.format != "" {
				args = append(args, "--format", tc.format)
			}
			if tc.outFlag {
				args = append(args, "--out", out, in)
			} else {
				args = append(args, in, out)
			}
			_, stderr, code := runMain(t, args...)
			if tc.wantError == "" {
				if code != 0 || stderr != "" {
					t.Errorf("exit %d, stderr %q; want success", code, stderr)
				}
			} else if code != 1 || !strings.Contains(stderr, tc.wantError) {
				t.Errorf("exit %d, stderr %q; want exit 1 with %q", code, stderr, tc.wantError)
			}
			if got, err := os.ReadFile(out); err != nil || string(got) != tc.wantOutput {
				t.Errorf("output is %q (%v); want %q", got, err, tc.wantOutput)
			}
		})
	}
}

func TestExportRejectsInputAsOutput(t *testing.T) {
	for _, tc := range []struct {
		name string
		link func(string, string) error
	}{
		{"same path", nil},
		{"symbolic link", os.Symlink},
		{"hard link", os.Link},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			in := writeRecords(t, dir, "source.mmdb", mmdbtype.Map{"country": mmdbtype.String("US")})
			before, err := os.ReadFile(in)
			if err != nil {
				t.Fatal(err)
			}
			out := in
			if tc.link != nil {
				out = filepath.Join(dir, "alias.mmdb")
				if err := tc.link(in, out); err != nil {
					t.Skip(err)
				}
			}
			_, stderr, code := runMain(t, "export", in, out)
			if code != 1 || !strings.Contains(stderr, "output must be a different file than the input") {
				t.Errorf("exit %d, stderr %q; want exit 1 explaining the same file", code, stderr)
			}
			if after, err := os.ReadFile(in); err != nil || !bytes.Equal(after, before) {
				t.Errorf("input changed from %d to %d bytes (%v)", len(before), len(after), err)
			}
		})
	}
}

// TestReadListWithByteOrderMark pins that a list starting with a UTF-8 byte
// order mark, as Excel's CSV UTF-8 export writes, keeps its first address.
func TestReadListWithByteOrderMark(t *testing.T) {
	dir := t.TempDir()
	csvPath := writeFile(t, dir, "a.csv", "network,c\n1.1.1.1,A\n8.8.8.8,B\n")
	db := filepath.Join(dir, "a.mmdb")
	if _, stderr, code := runMain(t, "import", "--csv", csvPath, db); code != 0 {
		t.Fatalf("import exited %d: %s", code, stderr)
	}
	list := writeFile(t, dir, "ips.txt", "\xef\xbb\xbf1.1.1.1\r\n8.8.8.8\r\n")

	stdout, stderr, code := runMain(t, "read", "-f", "csv", list, db)
	want := "ip,c,network\n1.1.1.1,A,1.1.1.1/32\n8.8.8.8,B,8.8.8.8/32\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, want)
	}
}

// TestReadStdin pins when read takes standard input: always with no address or
// file given, and otherwise only at a "-", in its place among the arguments.
func TestReadStdin(t *testing.T) {
	dir := t.TempDir()
	csvPath := writeFile(t, dir, "a.csv", "network,c\n1.1.1.1,A\n8.8.8.8,B\n9.9.9.9,C\n")
	db := filepath.Join(dir, "a.mmdb")
	if _, stderr, code := runMain(t, "import", "--csv", "--no-network", csvPath, db); code != 0 {
		t.Fatalf("import exited %d: %s", code, stderr)
	}
	list := writeFile(t, dir, "ips.txt", "9.9.9.9\n")

	tests := []struct {
		args []string
		want string
	}{
		{nil, "8.8.8.8,B\n"},
		{[]string{"1.1.1.1"}, "1.1.1.1,A\n"},
		{[]string{list}, "9.9.9.9,C\n"},
		{[]string{"-"}, "8.8.8.8,B\n"},
		{[]string{"/dev/stdin"}, "8.8.8.8,B\n"},
		{[]string{"1.1.1.1", "-", list}, "1.1.1.1,A\n8.8.8.8,B\n9.9.9.9,C\n"},
	}
	for _, tc := range tests {
		args := append([]string{"read", "-f", "csv", "--no-header"}, append(tc.args, db)...)
		cmd := mainCmd(t, nil, args...)
		cmd.Stdin = strings.NewReader("8.8.8.8\n")
		stdout, stderr, code := runCmd(t, cmd)
		if code != 0 || stdout != tc.want || stderr != "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want %q", tc.args, code, stdout, stderr, tc.want)
		}
	}
}

// TestReadLeavesOpenStdin pins that read answers an address while its standard
// input is a pipe nobody writes to or closes, as a CI step can leave it.
func TestReadLeavesOpenStdin(t *testing.T) {
	dir := t.TempDir()
	csvPath := writeFile(t, dir, "a.csv", "network,c\n1.1.1.1,A\n")
	db := filepath.Join(dir, "a.mmdb")
	if _, stderr, code := runMain(t, "import", "--csv", "--no-network", csvPath, db); code != 0 {
		t.Fatalf("import exited %d: %s", code, stderr)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	cmd := mainCmd(t, nil, "read", "1.1.1.1", db)
	cmd.Stdin = r
	timer := time.AfterFunc(10*time.Second, func() { w.Close() })
	stdout, stderr, code := runCmd(t, cmd)
	if !timer.Stop() {
		t.Error("read waited for standard input to end")
	}
	if want := "{\"c\":\"A\",\"ip\":\"1.1.1.1\"}\n"; code != 0 || stdout != want || stderr != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, want)
	}
}

func TestExitStatus(t *testing.T) {
	dir := t.TempDir()
	csvPath := writeFile(t, dir, "a.csv", "network,country\n1.0.0.0/24,AU\n8.8.8.8,US\n")
	ragged := writeFile(t, dir, "ragged.csv", "network,country\n1.0.0.0/24,AU\n8.8.8.8,US,extra\n")
	db := filepath.Join(dir, "a.mmdb")
	if _, stderr, code := runMain(t, "import", "--csv", csvPath, db); code != 0 {
		t.Fatalf("import exited %d: %s", code, stderr)
	}

	// The first node's two records point past the end of the file.
	b, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
	// A string that says it runs past the end of the file, in 8.8.8.8's record.
	badData := writeFile(t, dir, "bad-data.mmdb", strings.Replace(string(b), "BUS", "\x5dUS", 1))
	copy(b, bytes.Repeat([]byte{0xff}, 8))
	corrupt := writeFile(t, dir, "corrupt.mmdb", string(b))
	list := writeFile(t, dir, "list.csv", "ip\n8.8.8.8\n")
	nan := mmdbtype.Float32(math.NaN())
	strDB := writeRecords(t, dir, "str.mmdb", mmdbtype.String("x"))
	nanDB := writeRecords(t, dir, "nan.mmdb", mmdbtype.Map{"a": mmdbtype.String("x"), "f": nan})
	nested := writeRecords(t, dir, "nested.mmdb",
		mmdbtype.Map{"a": mmdbtype.String("x"), "f": nan, "l": mmdbtype.Slice{nan}})
	both := writeRecords(t, dir, "both.mmdb", mmdbtype.Map{"l": mmdbtype.Slice{nan}}, mmdbtype.String("x"))

	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"import a ragged csv", []string{"import", "--csv", ragged, filepath.Join(dir, "r.mmdb")},
			1, "", "err: input scanning failed: "},
		{"import a missing file",
			[]string{"import", "--csv", filepath.Join(dir, "no.csv"), filepath.Join(dir, "n.mmdb")},
			1, "", "err: invalid input file "},
		{"verify a valid file", []string{"verify", db}, 0, "valid\n", ""},
		{"verify a corrupt file", []string{"verify", corrupt}, 1, "invalid: ", ""},
		{"verify a missing file", []string{"verify", filepath.Join(dir, "no.mmdb")},
			1, "", "err: couldn't open mmdb file: "},
		{"read an address the file lacks", []string{"read", "9.9.9.9", db},
			0, "", "err: couldn't get data for 9.9.9.9\n"},
		{"read --exit-status, every address answered",
			[]string{"read", "--exit-status", "8.8.8.8", "1.0.0.0/31", db}, 0, "{", ""},
		{"read --exit-status, an address the file lacks",
			[]string{"read", "--exit-status", "9.9.9.9", "8.8.8.8", db},
			3, "{", "err: couldn't get data for 9.9.9.9\n"},
		{"read --exit-status as csv", []string{"read", "--exit-status", "-f", "csv", "8.8.8.8", "9.9.9.9", db},
			3, "ip,country,network\n8.8.8.8,US,8.8.8.8/32\n", ""},
		{"read --exit-status, a mistyped address", []string{"read", "--exit-status", "8.8.8.l", db},
			3, "", "err: 8.8.8.l is no address, range, CIDR or file\n"},
		{"read, a mistyped address", []string{"read", "8.8.8.l", db},
			0, "", "err: 8.8.8.l is no address, range, CIDR or file\n"},
		{"read, a mistyped file beside an address, as csv",
			[]string{"read", "-f", "csv", "8.8.8.8", "ips.txtt", db},
			0, "ip,country,network\n8.8.8.8,US,8.8.8.8/32\n", "err: ips.txtt is no address, range, CIDR or file\n"},
		{"read, a list with a header", []string{"read", list, db}, 0, "{", ""},
		{"read --exit-status, a corrupt mmdb file", []string{"read", "--exit-status", "8.8.8.8", badData},
			1, "", "err: couldn't get data for 8.8.8.8\nerr: couldn't read data for 8.8.8.8: "},
		{"read, a corrupt mmdb file", []string{"read", "8.8.8.8", badData},
			0, "", "err: couldn't get data for 8.8.8.8\n"},
		{"read --exit-status, a record that is no map", []string{"read", "--exit-status", "8.8.8.8", strDB},
			1, "", "err: couldn't get data for 8.8.8.8\nerr: couldn't read data for 8.8.8.8: "},
		{"read --exit-status, a record that is no map, as csv",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.8.8", strDB},
			1, "", "err: couldn't read data for 8.8.8.8: "},
		{"read --exit-status, a record that is no map beside a missing address",
			[]string{"read", "--exit-status", "9.9.9.9", "8.8.8.8", strDB},
			1, "", "err: couldn't get data for 9.9.9.9\nerr: couldn't get data for 8.8.8.8\n"},
		{"read --exit-status, a NaN", []string{"read", "--exit-status", "8.8.8.8", nanDB},
			1, "", "err: couldn't print data for 8.8.8.8\n" +
				"err: couldn't print data for 8.8.8.8: json: unsupported value: NaN\n"},
		{"read, a NaN", []string{"read", "8.8.8.8", nanDB},
			0, "", "err: couldn't print data for 8.8.8.8\n"},
		{"read --exit-status, a NaN as csv", []string{"read", "--exit-status", "-f", "csv", "8.8.8.8", nanDB},
			0, "ip,a,f\n8.8.8.8,x,NaN\n", ""},
		{"read --exit-status, a nested NaN as csv",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.8.8", nested},
			1, "ip,a,f,l\n8.8.8.8,x,NaN,\n", "err: couldn't print l for 8.8.8.8\n"},
		{"read --exit-status, a nested NaN before a record that is no map",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.8.8", "8.8.9.8", both},
			1, "ip,l\n8.8.8.8,\n", "err: couldn't print l for 8.8.8.8\nerr: couldn't read data for 8.8.9.8: "},
		{"read, a nested NaN as tsv", []string{"read", "-f", "tsv", "8.8.8.8", nested},
			0, "ip\ta\tf\tl\n8.8.8.8\tx\tNaN\t\n", "err: couldn't print l for 8.8.8.8\n"},
		{"read --exit-status, an IPv6 address in an IPv4 file",
			[]string{"read", "--exit-status", "2001:db8::1", nanDB},
			3, "", "err: couldn't get data for 2001:db8::1\n"},
		{"export a nested NaN as csv", []string{"export", "-f", "csv", nested},
			0, "range,a,f,l\n8.8.8.0/24,x,NaN,\n", "warn: couldn't print l for 8.8.8.0/24\n"},
		{"export a nested NaN as tsv", []string{"export", "-f", "tsv", nested},
			0, "range\ta\tf\tl\n8.8.8.0/24\tx\tNaN\t\n", "warn: couldn't print l for 8.8.8.0/24\n"},
		{"read --exit-status, a list with a header", []string{"read", "--exit-status", list, db}, 0, "{", ""},
		{"read --exit-status, a missing mmdb file",
			[]string{"read", "--exit-status", "8.8.8.8", filepath.Join(dir, "no.mmdb")},
			1, "", "err: couldn't open mmdb file "},
		{"completion of an unknown shell", []string{"completion", "bogus"},
			1, "err: bogus is not a valid subcommand\n", ""},
		{"import with an empty backup suffix", []string{"import", "--csv", "--backup", "", csvPath, db},
			1, "", "err: --backup needs a suffix, such as .bak\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runMain(t, tc.args...)
			if code != tc.code {
				t.Errorf("exit %d, want %d; stderr: %s", code, tc.code, stderr)
			}
			if !strings.HasPrefix(stdout, tc.stdout) || (tc.stdout == "" && stdout != "") {
				t.Errorf("stdout %q, want it to start with %q", stdout, tc.stdout)
			}
			if !strings.HasPrefix(stderr, tc.stderr) || (tc.stderr == "" && stderr != "") {
				t.Errorf("stderr %q, want it to start with %q", stderr, tc.stderr)
			}
		})
	}
}

// TestUnprintableOutsideColumns pins that CSV and TSV read and export report
// and fail on unprintable values only when those keys are among the output's
// columns, named by the first record.
func TestUnprintableOutsideColumns(t *testing.T) {
	dir := t.TempDir()
	nan := mmdbtype.Float32(math.NaN())

	// 8.8.8.0/24 sets the columns to "a"; 8.8.9.0/24 carries an unprintable "l"
	// outside them.
	dropped := writeRecords(t, dir, "dropped.mmdb",
		mmdbtype.Map{"a": mmdbtype.String("x")},
		mmdbtype.Map{"a": mmdbtype.String("y"), "l": mmdbtype.Slice{nan}},
	)
	// 8.8.8.0/24 sets the columns to "a,b"; 8.8.9.0/24 has unprintable "b" (in
	// the columns) and "l" (outside them).
	mixed := writeRecords(t, dir, "mixed.mmdb",
		mmdbtype.Map{"a": mmdbtype.String("x"), "b": mmdbtype.String("z")},
		mmdbtype.Map{"a": mmdbtype.String("y"), "b": mmdbtype.Slice{nan}, "l": mmdbtype.Slice{nan}},
	)
	// 8.8.8.0/24 is an empty map, so export has only the range column.
	emptyFirst := writeRecords(t, dir, "empty-first.mmdb",
		mmdbtype.Map{},
		mmdbtype.Map{"l": mmdbtype.Slice{nan}},
	)

	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{
			"read --exit-status csv drops unprintable field outside columns",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.8.8", "8.8.9.8", "8.8.9.9", dropped},
			0, "ip,a\n8.8.8.8,x\n8.8.9.8,y\n8.8.9.9,y\n", "",
		},
		{
			"read --exit-status tsv drops unprintable field outside columns",
			[]string{"read", "--exit-status", "-f", "tsv", "8.8.8.8", "8.8.9.8", dropped},
			0, "ip\ta\n8.8.8.8\tx\n8.8.9.8\ty\n", "",
		},
		{
			"read --exit-status csv --no-header drops unprintable field outside columns",
			[]string{"read", "--exit-status", "-f", "csv", "--no-header", "8.8.8.8", "8.8.9.8", dropped},
			0, "8.8.8.8,x\n8.8.9.8,y\n", "",
		},
		{
			"read csv without --exit-status drops unprintable field outside columns",
			[]string{"read", "-f", "csv", "8.8.8.8", "8.8.9.8", dropped},
			0, "ip,a\n8.8.8.8,x\n8.8.9.8,y\n", "",
		},
		{
			"read --exit-status csv reports unprintable field when first record defines it",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.9.8", "8.8.8.8", dropped},
			1, "ip,a,l\n8.8.9.8,y,\n8.8.8.8,x,\n", "err: couldn't print l for 8.8.9.8\n",
		},
		{
			"read --exit-status csv reports only unprintable fields in columns",
			[]string{"read", "--exit-status", "-f", "csv", "8.8.8.8", "8.8.9.8", mixed},
			1, "ip,a,b\n8.8.8.8,x,z\n8.8.9.8,y,\n", "err: couldn't print b for 8.8.9.8\n",
		},
		{
			"read tsv reports only unprintable fields in columns",
			[]string{"read", "-f", "tsv", "8.8.8.8", "8.8.9.8", mixed},
			0, "ip\ta\tb\n8.8.8.8\tx\tz\n8.8.9.8\ty\t\n", "err: couldn't print b for 8.8.9.8\n",
		},
		{
			"export csv ignores unprintable field outside columns",
			[]string{"export", "-f", "csv", dropped},
			0, "range,a\n8.8.8.0/24,x\n8.8.9.0/24,y\n", "",
		},
		{
			"export tsv ignores unprintable field outside columns",
			[]string{"export", "-f", "tsv", dropped},
			0, "range\ta\n8.8.8.0/24\tx\n8.8.9.0/24\ty\n", "",
		},
		{
			"export csv warns only for unprintable fields in columns",
			[]string{"export", "-f", "csv", mixed},
			0, "range,a,b\n8.8.8.0/24,x,z\n8.8.9.0/24,y,\n", "warn: couldn't print b for 8.8.9.0/24\n",
		},
		{
			"export tsv warns only for unprintable fields in columns",
			[]string{"export", "-f", "tsv", mixed},
			0, "range\ta\tb\n8.8.8.0/24\tx\tz\n8.8.9.0/24\ty\t\n", "warn: couldn't print b for 8.8.9.0/24\n",
		},
		{
			"export csv ignores unprintable field when first record has no keys",
			[]string{"export", "-f", "csv", emptyFirst},
			0, "range\n8.8.8.0/24\n8.8.9.0/24\n", "",
		},
		{
			"export tsv ignores unprintable field when first record has no keys",
			[]string{"export", "-f", "tsv", emptyFirst},
			0, "range\n8.8.8.0/24\n8.8.9.0/24\n", "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runMain(t, tc.args...)
			if code != tc.code {
				t.Errorf("exit %d, want %d; stderr: %q", code, tc.code, stderr)
			}
			if stdout != tc.stdout {
				t.Errorf("stdout %q, want %q", stdout, tc.stdout)
			}
			if stderr != tc.stderr {
				t.Errorf("stderr %q, want %q", stderr, tc.stderr)
			}
		})
	}
}

// TestFlagError pins that a bad flag prints the error and where the help is,
// with exit 2, in place of pflag's list of every flag before the error.
func TestFlagError(t *testing.T) {
	type flagCase struct {
		args []string
		cmd  string
		err  string
	}
	tests := []flagCase{
		{[]string{"--bogus"}, "", "unknown flag: --bogus"},
		{[]string{"bogus", "-x"}, "", "unknown shorthand flag: 'x' in -x"},
		{[]string{"import", "--in"}, "import", "flag needs an argument: --in"},
		{[]string{"import", "--size", "abc"}, "import",
			`invalid argument "abc" for "-s, --size" flag: record size must be auto, 24, 28 or 32`},
		{[]string{"read", "--nocolor=maybe", "8.8.8.8"}, "read",
			`invalid argument "maybe" for "--nocolor" flag: must be true or false`},
	}
	cmds := []string{"read", "import", "export", "diff", "verify", "metadata", "compress", "completion"}
	for _, cmd := range cmds {
		tests = append(tests, flagCase{[]string{cmd, "--bogus", "a.mmdb"}, cmd, "unknown flag: --bogus"})
	}
	prog := filepath.Base(os.Args[0])
	for _, tc := range tests {
		help := prog + " --help"
		if tc.cmd != "" {
			help = prog + " " + tc.cmd + " --help"
		}
		want := "err: " + tc.err + "\nsee '" + help + "'\n"
		stdout, stderr, code := runMain(t, tc.args...)
		if code != 2 || stdout != "" || stderr != want {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want exit 2 and stderr %q",
				tc.args, code, stdout, stderr, want)
		}
	}
}

// TestCompletion pins what the shell is offered after a flag: nothing after one
// that takes a value, so the shell lists file names, and the command's options
// again after one that takes none.
func TestCompletion(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{"mmdb import --in ", ""},
		{"mmdb import -i ", ""},
		{"mmdb import --out ", ""},
		{"mmdb import -f ", ""},
		{"mmdb export -o ", ""},
		{"mmdb import --backup ", ""},
		{"mmdb compress --backup ", ""},
		{"mmdb import --csv --no-", "--no-fields\n--no-network\n"},
		{"mmdb export --cidr-only --f", "--format\n"},
		{"mmdb read --nocolor --no-", "--no-header\n"},
		{"mmdb read --e", "--exit-status\n"},
	}
	for _, tc := range tests {
		stdout, stderr, code := runMainEnv(t, []string{"COMP_LINE=" + tc.line})
		if code != 0 || stdout != tc.want || stderr != "" {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want %q", tc.line, code, stdout, stderr, tc.want)
		}
	}
}

func runMain(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	return runMainEnv(t, nil, args...)
}

// runMainEnv runs main with env added to the test's environment.
func runMainEnv(t *testing.T, env []string, args ...string) (string, string, int) {
	t.Helper()
	return runCmd(t, mainCmd(t, env, args...))
}

func mainCmd(t *testing.T, env []string, args ...string) *exec.Cmd {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, args...)
	cmd.Env = append(append(os.Environ(), env...), "MMDB_TEST_RUN_MAIN=1")
	return cmd
}

func runCmd(t *testing.T, cmd *exec.Cmd) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), 0
}

// writeRecords writes an IPv4 mmdb file holding records of a kind import can't
// build, at 8.8.8.0/24, 8.8.9.0/24 and so on.
func writeRecords(t *testing.T, dir, name string, records ...mmdbtype.DataType) string {
	t.Helper()
	tree, err := mmdbwriter.New(mmdbwriter.Options{IPVersion: 4})
	if err != nil {
		t.Fatal(err)
	}
	for i, record := range records {
		prefix := netip.PrefixFrom(netip.AddrFrom4([4]byte{8, 8, byte(8 + i), 0}), 24)
		if err := tree.Insert(prefix, record); err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	if _, err := tree.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return writeFile(t, dir, name, b.String())
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}
