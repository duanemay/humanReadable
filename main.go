// hr turns numbers in a column of text into human-readable sizes: 1536 becomes 1.5K.
//
// It reads files (or standard input) line by line and keeps everything else on the line as it was.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/duanemay/humanReadable/internal/human"
)

var version = "dev"

const usage = `hr: turn numbers in text into human-readable sizes (1536 -> 1.5K)

Usage:
  hr [options] [file...]
  hr [column] [unit] < input      (same as the old humanReadable.pl)

Reads the files, or standard input, and converts whole numbers in the chosen
column. Everything else on each line is kept as it was.

Options:
  -c, --column LIST   columns to convert, 1-based: 5 or 2,5 (default 1)
  -a, --all           convert every number on the line
  -u, --unit UNIT     the unit the numbers are already in: K, M, G, T, P or E
                      (du -k prints kilobytes, so: du -k | hr -u K)
      --si            powers of 1000 (k, M, G) instead of 1024
  -d, --decimals N    digits after the decimal point (default 1)
  -s, --suffix TEXT   text after the prefix, for example B gives 1.5KB
  -r, --reverse       turn sizes like 1.5G back into whole numbers
  -v, --version       print the version
  -h, --help          show this help

Examples:
  ls -l | hr -c 5
  du -k * | hr -u K
  df | hr -a -u K
  echo "1.5G 512M" | hr -r -a
`

type config struct {
	columns  []int
	all      bool
	reverse  bool
	opts     human.Options
	files    []string
	showVers bool
}

var unitArg = regexp.MustCompile(`^(?i)[kmgtpezy]?i?b?$`)

func parseArgs(args []string, stderr io.Writer) (config, error) {
	var c config
	fs := flag.NewFlagSet("hr", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	var cols string
	for _, n := range []string{"c", "column"} {
		fs.StringVar(&cols, n, "", "")
	}
	for _, n := range []string{"a", "all"} {
		fs.BoolVar(&c.all, n, false, "")
	}
	for _, n := range []string{"u", "unit"} {
		fs.StringVar(&c.opts.Unit, n, "", "")
	}
	fs.BoolVar(&c.opts.SI, "si", false, "")
	for _, n := range []string{"d", "decimals"} {
		fs.IntVar(&c.opts.Decimals, n, 1, "")
	}
	for _, n := range []string{"s", "suffix"} {
		fs.StringVar(&c.opts.Suffix, n, "", "")
	}
	for _, n := range []string{"r", "reverse"} {
		fs.BoolVar(&c.reverse, n, false, "")
	}
	for _, n := range []string{"v", "version"} {
		fs.BoolVar(&c.showVers, n, false, "")
	}
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	rest := fs.Args()

	// Old humanReadable.pl style: hr COLUMN [UNIT], reading standard input.
	if len(rest) > 0 && cols == "" && isWhole(rest[0]) && !fileExists(rest[0]) {
		cols = rest[0]
		rest = rest[1:]
		if len(rest) > 0 && c.opts.Unit == "" && unitArg.MatchString(rest[0]) && !fileExists(rest[0]) {
			c.opts.Unit = rest[0]
			rest = rest[1:]
		}
	}
	c.files = rest

	if cols == "" {
		cols = "1"
	}
	if !c.all {
		for _, p := range strings.Split(cols, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 1 {
				return c, fmt.Errorf("bad column %q: use numbers from 1, like 5 or 2,5", p)
			}
			c.columns = append(c.columns, n)
		}
	}
	if _, ok := human.UnitPower(c.opts.Unit); !ok {
		return c, fmt.Errorf("bad unit %q: use K, M, G, T, P or E", c.opts.Unit)
	}
	if c.opts.Decimals < 0 || c.opts.Decimals > 10 {
		return c, fmt.Errorf("decimals must be 0 to 10")
	}
	return c, nil
}

func isWhole(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func run(c config, in io.Reader, out io.Writer) error {
	convert := human.ToHuman
	if c.reverse {
		convert = human.ToBytes
	}
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	defer w.Flush()
	for {
		line, err := r.ReadString('\n')
		if len(line) > 0 {
			body := strings.TrimRight(line, "\r\n")
			end := line[len(body):]
			if _, werr := w.WriteString(human.Line(body, c.columns, convert, c.opts) + end); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func main() {
	c, err := parseArgs(os.Args[1:], os.Stderr)
	if err == flag.ErrHelp {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hr:", err)
		os.Exit(2)
	}
	if c.showVers {
		fmt.Println("hr", version)
		return
	}
	if len(c.files) == 0 {
		c.files = []string{"-"}
	}
	status := 0
	for _, name := range c.files {
		var in io.Reader = os.Stdin
		if name != "-" {
			f, err := os.Open(name)
			if err != nil {
				fmt.Fprintln(os.Stderr, "hr:", err)
				status = 1
				continue
			}
			in = f
			defer f.Close()
		}
		if err := run(c, in, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "hr:", err)
			os.Exit(1)
		}
	}
	os.Exit(status)
}
