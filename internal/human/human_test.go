package human

import "testing"

func TestFormat(t *testing.T) {
	bin := Options{Decimals: 1}
	si := Options{Decimals: 1, SI: true}
	cases := []struct {
		v    float64
		o    Options
		want string
	}{
		{0, bin, "0"},
		{1023, bin, "1023"},
		{1024, bin, "1.0K"},
		{1536, bin, "1.5K"},
		{1048576, bin, "1.0M"},
		{1073741824 * 3.25, bin, "3.2G"}, // round half to even in the 3rd digit is fine
		{-2048, bin, "-2.0K"},
		{1048575, bin, "1.0M"}, // 1023.999K rounds up a prefix, never "1024.0K"
		{1500, si, "1.5k"},
		{999, si, "999"},
		{2_500_000_000, si, "2.5G"},
		{1536, Options{Decimals: 0}, "2K"},
		{1536, Options{Decimals: 2, Suffix: "B"}, "1.50KB"},
		{1 << 60, bin, "1.0E"},
	}
	for _, c := range cases {
		if got := Format(c.v, c.o); got != c.want {
			t.Errorf("Format(%v, %+v) = %q, want %q", c.v, c.o, got, c.want)
		}
	}
}

func TestToHumanWithUnit(t *testing.T) {
	o := Options{Decimals: 1, Unit: "K"}
	if got := ToHuman("2048", o); got != "2.0M" {
		t.Errorf("2048 K = %q, want 2.0M", got)
	}
	o.Unit = "M"
	if got := ToHuman("512", o); got != "512.0M" {
		t.Errorf("512 M = %q, want 512.0M", got)
	}
	if got := ToHuman("abc", o); got != "abc" {
		t.Errorf("non-number changed: %q", got)
	}
	if got := ToHuman("1.5", o); got != "1.5" {
		t.Errorf("decimal input changed: %q", got)
	}
}

func TestParseAndToBytes(t *testing.T) {
	cases := []struct {
		in   string
		si   bool
		want float64
	}{
		{"1.5K", false, 1536},
		{"1.5k", true, 1500},
		{"1.5KiB", true, 1536},
		{"2M", false, 2097152},
		{"2MB", true, 2000000},
		{"512", false, 512},
		{".5G", false, 536870912},
	}
	for _, c := range cases {
		got, ok := Parse(c.in, c.si)
		if !ok || got != c.want {
			t.Errorf("Parse(%q, si=%v) = %v, %v; want %v", c.in, c.si, got, ok, c.want)
		}
	}
	if _, ok := Parse("hello", false); ok {
		t.Error("Parse(hello) should fail")
	}
	o := Options{Decimals: 1}
	if got := ToBytes("1.5G", o); got != "1610612736" {
		t.Errorf("ToBytes(1.5G) = %q", got)
	}
	if got := ToBytes("1.5G", Options{Decimals: 1, Unit: "K"}); got != "1572864" {
		t.Errorf("ToBytes(1.5G) in K = %q", got)
	}
	if got := ToBytes("drwxr-xr-x", o); got != "drwxr-xr-x" {
		t.Errorf("non-size changed: %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	o := Options{Decimals: 3}
	for _, n := range []string{"1024", "1048576", "5368709120"} {
		h := ToHuman(n, o)
		if back := ToBytes(h, o); back != n {
			t.Errorf("%s -> %s -> %s", n, h, back)
		}
	}
}

func TestUnitPower(t *testing.T) {
	for in, want := range map[string]int{"": 0, "k": 1, "K": 1, "KB": 1, "KiB": 1, "m": 2, "G": 3, "E": 6} {
		if got, ok := UnitPower(in); !ok || got != want {
			t.Errorf("UnitPower(%q) = %d, %v", in, got, ok)
		}
	}
	for _, bad := range []string{"X", "KK", "12"} {
		if _, ok := UnitPower(bad); ok {
			t.Errorf("UnitPower(%q) should fail", bad)
		}
	}
}

func TestLine(t *testing.T) {
	ls := "-rw-r--r--  1 djm  staff  1536 Dec 18 21:25 notes.txt"
	if got := Line(ls, []int{5}, ToHuman, Options{Decimals: 1}); got != "-rw-r--r--  1 djm  staff  1.5K Dec 18 21:25 notes.txt" {
		t.Errorf("ls line: %q", got)
	}
	// The old Perl script replaced the first matching text anywhere; this only touches the column.
	same := "1536 1536"
	if got := Line(same, []int{2}, ToHuman, Options{Decimals: 1}); got != "1536 1.5K" {
		t.Errorf("column 2: %q", got)
	}
	if got := Line("  2048\t4096 x", nil, ToHuman, Options{Decimals: 0}); got != "  2K\t4K x" {
		t.Errorf("all columns: %q", got)
	}
	if got := Line("", []int{1}, ToHuman, Options{}); got != "" {
		t.Errorf("empty: %q", got)
	}
}
