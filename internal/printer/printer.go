package printer

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Printer is a helper structure to format and write output in JSON, KeyValue, or Table format.
type Printer struct {
	w io.Writer
}

// New creates a new Printer instance.
func New(w io.Writer) *Printer {
	return &Printer{
		w: w,
	}
}

// JSON prints the given value as a formatted JSON string with 2 spaces indent.
func (p *Printer) JSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = p.w.Write(append(b, '\n'))
	return err
}

// KeyValue prints a list of key-value pairs aligned using tabwriter.
func (p *Printer) KeyValue(pairs [][2]string) error {
	w := tabwriter.NewWriter(p.w, 0, 8, 2, ' ', 0)
	for _, pair := range pairs {
		if _, err := fmt.Fprintf(w, "%s:\t%s\n", pair[0], pair[1]); err != nil {
			return err
		}
	}
	return w.Flush()
}

// Table prints a table with a header and rows aligned using tabwriter.
// If the rows are empty, it prints "該当するデータがありません".
func (p *Printer) Table(header []string, rows [][]string) error {
	if len(rows) == 0 {
		_, err := fmt.Fprintln(p.w, "該当するデータがありません")
		return err
	}
	w := tabwriter.NewWriter(p.w, 0, 8, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, strings.Join(header, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return w.Flush()
}
