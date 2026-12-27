package main

import (
	"bytes"
	"fmt"
	"text/template"
)

type item struct {
	Name  string
	Count int
}

type report struct {
	Title string
	Items []item
}

const source = `{{.Title}}
{{range .Items}}- {{.Name}}: {{.Count}}
{{else}}(empty)
{{end}}`

var input = report{
	Title: "ยอดขายวันนี้",
	Items: []item{{"ชาไทย", 12}, {"Coffee", 7}, {"ข้าวผัด", 3}, {"น้ำ", 0}, {"Tea", 14}, {"มะม่วง", 25}},
}

// A literal oracle keeps both implementations honest, including the last LF.
const expected = "ยอดขายวันนี้\n- ชาไทย: 12\n- Coffee: 7\n- ข้าวผัด: 3\n- น้ำ: 0\n- Tea: 14\n- มะม่วง: 25\n"

func parseReport() (*template.Template, error) {
	return template.New("report").Parse(source)
}

// A nil template selects per-request parsing. Both paths execute the same
// template against the same data and reuse one output buffer sequentially.
func render(dst *bytes.Buffer, parsed *template.Template, data *report) error {
	dst.Reset()
	if parsed == nil {
		t, err := parseReport()
		if err != nil {
			return err
		}
		parsed = t
	}
	return parsed.Execute(dst, data)
}

func prepare(mode string) (*template.Template, error) {
	switch mode {
	case "each":
		return nil, nil
	case "once":
		return parseReport()
	default:
		return nil, fmt.Errorf("unknown mode %q", mode)
	}
}

func requests(parsed *template.Template, n int) (int64, error) {
	var dst bytes.Buffer
	var total int64
	for i := 0; i < n; i++ {
		if err := render(&dst, parsed, &input); err != nil {
			return total, fmt.Errorf("request %d: %w", i+1, err)
		}
		if !bytes.Equal(dst.Bytes(), []byte(expected)) {
			return total, fmt.Errorf("request %d: output mismatch", i+1)
		}
		total += int64(dst.Len())
	}
	return total, nil
}
