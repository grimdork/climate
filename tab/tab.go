// Package tab provides simple functions for tabulated output on the terminal.
package tab

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"unicode/utf8"
)

// Tabulate takes the input string, splits it into lines and columns, and returns it in a tabulated string.
// If twoColMode is true, it treats the first word as the first column and the rest of the line as the second column.
func Tabulate(input string, twoColMode bool) (string, error) {
	rows, err := SplitColumns(input, twoColMode)
	if err != nil {
		return "", err
	}

	return formatRows(rows)
}

// TabulateCSV parses CSV input and returns it as aligned columns.
// The first row is treated as a header and separated from the data by a dashed line.
func TabulateCSV(input string) (string, error) {
	r := csv.NewReader(strings.NewReader(input))
	rows, err := r.ReadAll()
	if err != nil {
		return "", err
	}

	if len(rows) == 0 {
		return "", nil
	}

	// Find max width per column across all rows
	var maxCols int
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	widths := make([]int, maxCols)
	for _, row := range rows {
		for i, cell := range row {
			if w := utf8.RuneCountInString(cell); w > widths[i] {
				widths[i] = w
			}
		}
	}

	// Build separator dashes matching the widest cell in each column
	dashes := make([]string, len(widths))
	for i, w := range widths {
		dashes[i] = strings.Repeat("-", w)
	}

	var b strings.Builder
	w := tabwriter.NewWriter(&b, 1, 0, 2, ' ', 0)

	fmt.Fprintln(w, strings.Join(rows[0], "\t"))
	fmt.Fprintln(w, strings.Join(dashes, "\t"))

	for _, row := range rows[1:] {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}

	w.Flush()
	return b.String(), nil
}

// SplitColumns reads lines from the input string, splits them into columns based on whitespace, and returns the rows.
// If twoColMode is true, it treats the first word as the first column and the rest of the line as the second column.
func SplitColumns(input string, twoColMode bool) ([][]string, error) {
	var rows [][]string

	err := readLines(input, func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}

		var fields []string
		if twoColMode {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				if len(parts) > 1 {
					fields = []string{parts[0], strings.Join(parts[1:], " ")}
				} else {
					fields = []string{parts[0], ""}
				}
			}
		} else {
			fields = strings.Fields(line)
		}

		if len(fields) > 0 {
			rows = append(rows, fields)
		}
	})

	return rows, err
}

func readLines(input string, fn func(string)) error {
	r := bufio.NewReader(strings.NewReader(input))
	for {
		line, err := r.ReadString('\n')
		eof := err == io.EOF
		if err != nil && !eof {
			return err
		}
		if eof && line == "" {
			break
		}
		line = strings.TrimRight(line, "\r\n")
		fn(line)
		if eof {
			break
		}
	}
	return nil
}

func formatRows(rows [][]string) (string, error) {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 1, 0, 2, ' ', 0)

	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}

	w.Flush()
	return b.String(), nil
}

// SplitColumnsTSV reads TSV input and preserves empty cells. Returns rows as [][]string.
func SplitColumnsTSV(input string) ([][]string, error) {
	var rows [][]string

	err := readLines(input, func(line string) {
		if line == "" {
			return
		}
		fields := strings.Split(line, "\t")
		rows = append(rows, fields)
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// TabulateTSV parses an input string as TSV (tab-separated values) and preserves empty cells.
// Unlike Tabulate which splits on any whitespace, TabulateTSV will treat consecutive tabs as empty columns.
func TabulateTSV(input string) (string, error) {
	rows, err := SplitColumnsTSV(input)
	if err != nil {
		return "", err
	}
	return formatRows(rows)
}
