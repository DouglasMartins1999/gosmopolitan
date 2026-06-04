package main

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"os"
	"regexp"
	"strings"
	"text/template"
)

var failures []string

func check(name string, err error) {
	if err != nil {
		failures = append(failures, fmt.Sprintf("%s: %v", name, err))
		fmt.Printf("FAIL %s: %v\n", name, err)
	}
}

type xmlDoc struct {
	XMLName xml.Name `xml:"root"`
	Name    string   `xml:"name,attr"`
	Value   string   `xml:"value"`
}

func main() {
	testCSV()
	testXML()
	testRegexp()
	testTemplate()

	if len(failures) > 0 {
		fmt.Printf("\n%d failures\n", len(failures))
		os.Exit(1)
	}
	fmt.Println("\nAll stdlib text probes PASSED")
}

func testCSV() {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	rows := [][]string{{"name", "value"}, {"alpha", "1"}, {"beta", "2,3"}}
	for _, row := range rows {
		check("csv.Write", w.Write(row))
	}
	w.Flush()
	check("csv.Flush", w.Error())

	r := csv.NewReader(bytes.NewReader(buf.Bytes()))
	out, err := r.ReadAll()
	check("csv.ReadAll", err)
	if len(out) != len(rows) || out[2][1] != "2,3" {
		check("csv.RoundTrip", fmt.Errorf("unexpected rows %v", out))
		return
	}
	fmt.Println("PASS CSV")
}

func testXML() {
	in := xmlDoc{Name: "demo", Value: "hello"}
	b, err := xml.Marshal(in)
	check("xml.Marshal", err)
	var out xmlDoc
	check("xml.Unmarshal", xml.Unmarshal(b, &out))
	if out.Name != in.Name || out.Value != in.Value {
		check("xml.RoundTrip", fmt.Errorf("got %+v", out))
		return
	}
	fmt.Println("PASS XML")
}

func testRegexp() {
	re := regexp.MustCompile(`(?m)^item:(\w+)=([0-9]+)$`)
	text := "item:alpha=10\nitem:beta=20\n"
	matches := re.FindAllStringSubmatch(text, -1)
	if len(matches) != 2 || matches[1][1] != "beta" || matches[1][2] != "20" {
		check("regexp.FindAllStringSubmatch", fmt.Errorf("got %v", matches))
		return
	}
	fmt.Println("PASS Regexp")
}

func testTemplate() {
	tpl, err := template.New("x").Parse(`{{.Title}}:{{range $i, $v := .Items}}{{if $i}},{{end}}{{$v}}{{end}}`)
	check("template.Parse", err)
	var buf bytes.Buffer
	data := struct {
		Title string
		Items []string
	}{Title: "list", Items: []string{"a", "b", "c"}}
	check("template.Execute", tpl.Execute(&buf, data))
	if strings.TrimSpace(buf.String()) != "list:a,b,c" {
		check("template.Output", fmt.Errorf("got %q", buf.String()))
		return
	}
	fmt.Println("PASS Template")
}
