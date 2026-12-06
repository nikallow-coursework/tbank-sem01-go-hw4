package benchmark

import (
	"fmt"
	"io"
	"path/filepath"
)

// ReportWriter presents every required field of a valid Report without modifying it or recomputing its statistics.
// It writes only to the supplied writer, which it neither closes nor retains, and returns any write errors.
type ReportWriter interface {
	Write(w io.Writer, report Report) error
}

// WriterFor selects the report format by file extension.
func WriterFor(path string) (ReportWriter, error) {
	if filepath.Ext(path) != ".md" {
		return nil, fmt.Errorf("benchmark output path %q must have a .md extension", path)
	}

	return MarkdownWriter{}, nil
}
