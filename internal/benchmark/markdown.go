package benchmark

import (
	"io"
	"net/url"
	"strings"
	"text/template"
)

var markdown = template.Must(template.New("benchmark").Funcs(template.FuncMap{
	"link": markdownLink,
	"percent": func(value float64) float64 {
		return value * 100
	},
}).Parse(`# Rendering benchmark

## Environment

{{with .Environment -}}
- OS: {{.OS}}
- Architecture: {{.Arch}}
- Go version: {{.GoVersion}}
- CPUs: {{.NumCPU}}
- GOMAXPROCS: {{.GOMAXPROCS}}
{{end}}
## Configuration

{{with .Config -}}
- Resolution: {{.Width}}x{{.Height}}
- Iterations: {{.Iterations}}
- Seed: {{.Seed}}
- Gamma: {{printf "%g" .Gamma}}
- Symmetry: {{.Symmetry}}
- Viewport half extent: {{printf "%g" .ViewportHalfExtent}}
- Buffer budget: {{.BufferBudgetBytes}} bytes
{{end -}}
- Repeats: {{.Repeats}}

### Transformations

| Variation | Weight | A | B | C | D | E | F |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
{{range .Config.Transformations -}}
| {{.Name}} | {{printf "%g" .Weight}} | {{printf "%g" .Affine.A}} | {{printf "%g" .Affine.B}} | {{printf "%g" .Affine.C}} | {{printf "%g" .Affine.D}} | {{printf "%g" .Affine.E}} | {{printf "%g" .Affine.F}} |
{{end}}
### Palette

| R | G | B |
| ---: | ---: | ---: |
{{range .Config.Palette -}}
| {{printf "%g" .R}} | {{printf "%g" .G}} | {{printf "%g" .B}} |
{{end}}
## Results

| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |
| ---: | ---: | ---: | ---: | ---: | --- |
{{range .Results -}}
| {{.Measurement.Threads}} | {{.ActiveWorkers}} | {{printf "%.6f" .MeanMS}} | {{printf "%.2f" .Speedup}} | {{printf "%.2f" (percent .Efficiency)}}% | [PNG]({{link .Measurement.PNGPath}}) |
{{end}}
### Individual measurements

{{range .Results -}}
- {{.Measurement.Threads}} workers: {{range $i, $duration := .Measurement.Durations}}{{if $i}}, {{end}}{{$duration}}{{end}}
{{end}}
Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
`))

// MarkdownWriter formats benchmark reports as Markdown.
type MarkdownWriter struct{}

func (MarkdownWriter) Write(w io.Writer, report Report) error {
	return markdown.Execute(w, report)
}

func markdownLink(name string) string {
	return strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
}
