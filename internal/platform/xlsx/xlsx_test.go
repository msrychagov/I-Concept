package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestWriteWorkbook(t *testing.T) {
	var out bytes.Buffer
	sheets := []Sheet{
		{Name: "Тест — последнее", Header: []string{"ФИО", "Балл"}, Rows: [][]any{{"Иванов <И.> & Ко", 3.5}, {"Петров", nil}, {"Сидоров", 4}}},
		{Name: "Очень длинное имя листа больше тридцати одного знака: [x]", Header: []string{"A"}, Rows: [][]any{}},
	}
	if err := Write(&out, sheets); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		files[f.Name] = string(data)
		var probe any
		if err := xml.Unmarshal(data, &probe); err != nil {
			t.Errorf("%s: invalid XML: %v", f.Name, err)
		}
	}
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml", "xl/worksheets/sheet2.xml"} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	sheet := files["xl/worksheets/sheet1.xml"]
	for _, want := range []string{"Иванов &lt;И.&gt; &amp; Ко", `<c r="B2" s="2"><v>3.5</v></c>`, `<c r="B4" s="2"><v>4</v></c>`, `<autoFilter ref="A1:B4"/>`} {
		if !strings.Contains(sheet, want) {
			t.Errorf("sheet1 has no %q", want)
		}
	}
	if strings.Contains(sheet, `r="B3"`) {
		t.Error("an empty cell is written")
	}
	if !strings.Contains(files["xl/workbook.xml"], `name="Очень длинное имя листа больше "`) {
		t.Errorf("sheet name not cut to 31: %s", files["xl/workbook.xml"])
	}
}

func TestColumn(t *testing.T) {
	for n, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 51: "AZ", 52: "BA", 701: "ZZ", 702: "AAA"} {
		if got := column(n); got != want {
			t.Errorf("column(%d) = %q, want %q", n, got, want)
		}
	}
}
