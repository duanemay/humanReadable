// Package human turns byte counts into short human-readable sizes (1536 -> 1.5K) and back.
package human

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Prefixes, smallest first. Index i means base^i.
const prefixes = "KMGTPEZY"

// Options controls how numbers are converted.
type Options struct {
	SI       bool // powers of 1000 instead of 1024
	Decimals int  // digits after the decimal point
	Suffix   string
	// Unit is the size the input numbers are already in ("" for bytes, or K, M, G...).
	Unit string
}

func (o Options) base() float64 {
	if o.SI {
		return 1000
	}
	return 1024
}

// UnitPower returns how many steps up a unit letter is: "" -> 0, K -> 1, M -> 2 ...
// ok is false for anything else.
func UnitPower(unit string) (power int, ok bool) {
	u := strings.ToUpper(strings.TrimSpace(unit))
	u = strings.TrimSuffix(strings.TrimSuffix(u, "B"), "I")
	if u == "" {
		return 0, true
	}
	if len(u) != 1 {
		return 0, false
	}
	i := strings.IndexByte(prefixes, u[0])
	if i < 0 {
		return 0, false
	}
	return i + 1, true
}

// Format writes value (in bytes) with the largest prefix that keeps it at 1 or more.
// Values smaller than one step stay as they are.
func Format(value float64, o Options) string {
	base := o.base()
	abs := math.Abs(value)
	if abs < base {
		if value == math.Trunc(value) {
			return strconv.FormatFloat(value, 'f', 0, 64)
		}
		return strconv.FormatFloat(value, 'f', o.Decimals, 64)
	}
	power := 0
	for power < len(prefixes) && abs >= math.Pow(base, float64(power+1)) {
		power++
	}
	scaled := value / math.Pow(base, float64(power))
	// Rounding can push 1023.96 up to "1024.0K": move to the next prefix instead.
	if power < len(prefixes) {
		r := math.Pow(10, float64(o.Decimals))
		if math.Abs(math.Round(scaled*r)/r) >= base {
			power++
			scaled = value / math.Pow(base, float64(power))
		}
	}
	p := string(prefixes[power-1])
	if o.SI && p == "K" {
		p = "k"
	}
	return strconv.FormatFloat(scaled, 'f', o.Decimals, 64) + p + o.Suffix
}

var sizeRe = regexp.MustCompile(`^([+-]?(?:\d+\.?\d*|\.\d+))\s*([kKmMgGtTpPeEzZyY]?)(i?)([bB]?)$`)

// Parse reads a size such as 1.5G, 512K, 2MiB or 1048576 and returns bytes.
// "i" (as in KiB) always means 1024; otherwise SI chooses 1000 or 1024.
func Parse(s string, si bool) (float64, bool) {
	m := sizeRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	power, _ := UnitPower(m[2])
	base := 1024.0
	if si && m[3] == "" {
		base = 1000
	}
	return n * math.Pow(base, float64(power)), true
}

var intRe = regexp.MustCompile(`^[+-]?\d+$`)

// ToHuman converts one field if it is a whole number; otherwise it returns the field unchanged.
func ToHuman(field string, o Options) string {
	if !intRe.MatchString(field) {
		return field
	}
	n, err := strconv.ParseFloat(field, 64)
	if err != nil {
		return field
	}
	power, _ := UnitPower(o.Unit)
	return Format(n*math.Pow(o.base(), float64(power)), o)
}

// ToBytes converts one field such as 1.5G back to a whole number of bytes (or of o.Unit).
func ToBytes(field string, o Options) string {
	if intRe.MatchString(field) {
		return field
	}
	n, ok := Parse(field, o.SI)
	if !ok {
		return field
	}
	power, _ := UnitPower(o.Unit)
	n /= math.Pow(o.base(), float64(power))
	if n == math.Trunc(n) || math.Abs(n) >= 1e15 {
		return strconv.FormatFloat(math.Round(n), 'f', 0, 64)
	}
	return strconv.FormatFloat(n, 'f', o.Decimals, 64)
}
