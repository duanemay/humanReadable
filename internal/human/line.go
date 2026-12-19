package human

import "regexp"

var fieldRe = regexp.MustCompile(`\S+`)

// Line converts fields in one line and keeps the spacing between fields as it was.
// columns are 1-based field numbers; empty means every field. convert is ToHuman or ToBytes.
func Line(line string, columns []int, convert func(string, Options) string, o Options) string {
	want := map[int]bool{}
	for _, c := range columns {
		want[c] = true
	}
	spans := fieldRe.FindAllStringIndex(line, -1)
	if len(spans) == 0 {
		return line
	}
	out := make([]byte, 0, len(line)+8)
	prev := 0
	for i, sp := range spans {
		out = append(out, line[prev:sp[0]]...)
		field := line[sp[0]:sp[1]]
		if len(columns) == 0 || want[i+1] {
			field = convert(field, o)
		}
		out = append(out, field...)
		prev = sp[1]
	}
	out = append(out, line[prev:]...)
	return string(out)
}
