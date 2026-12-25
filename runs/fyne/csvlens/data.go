package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// SortOrder describes the active sort direction on a column.
type SortOrder int

const (
	SortNone SortOrder = iota
	SortAsc
	SortDesc
)

// Dataset holds parsed CSV data along with precomputed search and sort indexes
// so filtering and sorting 50,000+ rows stays instantaneous.
type Dataset struct {
	Path           string
	Name           string
	Headers        []string
	Rows           [][]string
	RowLower       []string
	NumericCols    []bool
	NumericVals    [][]float64
	NumericValid   [][]bool
	CategoryCol    int
	CategoryValues []string
	ColWidths      []float32
}

// LoadCSVFile parses a local CSV file into a Dataset.
func LoadCSVFile(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ds, err := LoadCSV(bufio.NewReaderSize(f, 256*1024), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	ds.Path = path
	return ds, nil
}

// LoadCSV reads all records from r, detects numeric & categorical columns,
// and builds lowercase search strings for fast substring filtering.
func LoadCSV(r io.Reader, name string) (*Dataset, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.ReuseRecord = false

	headers, err := cr.Read()
	if err != nil {
		if err == io.EOF {
			return &Dataset{Name: name, CategoryCol: -1}, nil
		}
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	if len(headers) > 0 {
		headers[0] = strings.TrimPrefix(headers[0], "\uFEFF")
	}

	numCols := len(headers)
	rows := make([][]string, 0, 1024)
	rowLower := make([]string, 0, 1024)

	var sb strings.Builder
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row %d: %w", len(rows)+1, err)
		}
		if len(rec) < numCols {
			padded := make([]string, numCols)
			copy(padded, rec)
			rec = padded
		} else if len(rec) > numCols {
			rec = rec[:numCols]
		}
		rows = append(rows, rec)

		sb.Reset()
		for i, cell := range rec {
			if i > 0 {
				sb.WriteByte(0)
			}
			sb.WriteString(strings.ToLower(cell))
		}
		rowLower = append(rowLower, sb.String())
	}

	ds := &Dataset{
		Name:        name,
		Headers:     headers,
		Rows:        rows,
		RowLower:    rowLower,
		CategoryCol: -1,
	}
	ds.analyzeColumns()
	return ds, nil
}

func (ds *Dataset) analyzeColumns() {
	numCols := len(ds.Headers)
	numRows := len(ds.Rows)

	ds.NumericCols = make([]bool, numCols)
	ds.NumericVals = make([][]float64, numCols)
	ds.NumericValid = make([][]bool, numCols)
	ds.ColWidths = make([]float32, numCols)

	// Detect numeric columns by sampling first 500 non-empty rows, then pre-parsing all rows.
	sampleLimit := numRows
	if sampleLimit > 500 {
		sampleLimit = 500
	}

	for c := 0; c < numCols; c++ {
		nonEmpty := 0
		numericCount := 0
		maxChars := len(ds.Headers[c]) + 3 // room for sort arrow
		for r := 0; r < sampleLimit; r++ {
			v := strings.TrimSpace(ds.Rows[r][c])
			if l := len(v); l > maxChars {
				maxChars = l
			}
			if v == "" {
				continue
			}
			nonEmpty++
			if _, ok := parseNumeric(v); ok {
				numericCount++
			}
		}

		// Estimate comfortable readable width in Fyne dp units.
		width := float32(maxChars)*8.0 + 28
		if width < 106 {
			width = 106
		}
		if width > 240 {
			width = 240
		}
		// Give extra room to status column for indicator dot + longest status label.
		if strings.EqualFold(strings.TrimSpace(ds.Headers[c]), "status") && width < 118 {
			width = 118
		}
		ds.ColWidths[c] = width

		if nonEmpty > 0 && numericCount == nonEmpty {
			vals := make([]float64, numRows)
			valid := make([]bool, numRows)
			allNumeric := true
			for r := 0; r < numRows; r++ {
				v := strings.TrimSpace(ds.Rows[r][c])
				if v == "" {
					continue
				}
				f, ok := parseNumeric(v)
				if !ok {
					allNumeric = false
					break
				}
				vals[r] = f
				valid[r] = true
			}
			if allNumeric {
				ds.NumericCols[c] = true
				ds.NumericVals[c] = vals
				ds.NumericValid[c] = valid
			}
		}
	}

	ds.detectCategoryColumn()
}

func (ds *Dataset) detectCategoryColumn() {
	numCols := len(ds.Headers)
	if numCols == 0 || len(ds.Rows) == 0 {
		ds.CategoryCol = -1
		return
	}

	// Prefer a column named "status" (case-insensitive) when present.
	preferred := -1
	for c, h := range ds.Headers {
		if strings.EqualFold(strings.TrimSpace(h), "status") {
			preferred = c
			break
		}
	}

	extractUnique := func(col int, maxUnique int) ([]string, bool) {
		seen := make(map[string]struct{}, 16)
		for _, row := range ds.Rows {
			v := strings.TrimSpace(row[col])
			if v == "" {
				continue
			}
			if _, ok := seen[v]; !ok {
				if len(seen) >= maxUnique {
					return nil, false
				}
				seen[v] = struct{}{}
			}
		}
		if len(seen) == 0 {
			return nil, false
		}
		vals := make([]string, 0, len(seen))
		for v := range seen {
			vals = append(vals, v)
		}
		slices.Sort(vals)
		return vals, true
	}

	if preferred >= 0 {
		if vals, ok := extractUnique(preferred, 50); ok {
			ds.CategoryCol = preferred
			ds.CategoryValues = vals
			return
		}
	}

	// Fallback: first non-numeric column with 2..20 unique values.
	for c := 0; c < numCols; c++ {
		if ds.NumericCols[c] {
			continue
		}
		if vals, ok := extractUnique(c, 20); ok && len(vals) >= 2 {
			ds.CategoryCol = c
			ds.CategoryValues = vals
			return
		}
	}
	ds.CategoryCol = -1
}

func parseNumeric(s string) (float64, bool) {
	cleaned := strings.TrimSpace(s)
	cleaned = strings.TrimPrefix(cleaned, "$")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	if cleaned == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

// FilterAndSort returns row indices matching query and categoryFilter,
// ordered by sortCol and sortOrder.
func (ds *Dataset) FilterAndSort(query, categoryFilter string, sortCol int, sortOrder SortOrder) []int {
	if ds == nil || len(ds.Rows) == 0 {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	useCat := ds.CategoryCol >= 0 && categoryFilter != "" && categoryFilter != "All"

	indices := make([]int, 0, len(ds.Rows))
	for i := range ds.Rows {
		if useCat && ds.Rows[i][ds.CategoryCol] != categoryFilter {
			continue
		}
		if q != "" && !strings.Contains(ds.RowLower[i], q) {
			continue
		}
		indices = append(indices, i)
	}

	if sortOrder != SortNone && sortCol >= 0 && sortCol < len(ds.Headers) {
		ds.SortIndices(indices, sortCol, sortOrder)
	}
	return indices
}

// SortIndices sorts row indices in place using numeric comparison for numeric columns
// and case-insensitive lexicographical comparison for text columns.
func (ds *Dataset) SortIndices(indices []int, col int, order SortOrder) {
	if ds == nil || order == SortNone || col < 0 || col >= len(ds.Headers) {
		return
	}

	if ds.NumericCols[col] {
		vals := ds.NumericVals[col]
		valid := ds.NumericValid[col]
		slices.SortStableFunc(indices, func(a, b int) int {
			va, vb := valid[a], valid[b]
			if va != vb {
				if !va {
					return 1
				}
				return -1
			}
			var cmp int
			if vals[a] < vals[b] {
				cmp = -1
			} else if vals[a] > vals[b] {
				cmp = 1
			}
			if order == SortDesc {
				return -cmp
			}
			return cmp
		})
		return
	}

	rows := ds.Rows
	slices.SortStableFunc(indices, func(a, b int) int {
		cmp := strings.Compare(strings.ToLower(rows[a][col]), strings.ToLower(rows[b][col]))
		if order == SortDesc {
			return -cmp
		}
		return cmp
	})
}

// ExportCSV writes headers followed by the rows referenced by indices.
func (ds *Dataset) ExportCSV(w io.Writer, indices []int) error {
	if ds == nil {
		return fmt.Errorf("no dataset loaded")
	}
	bw := bufio.NewWriterSize(w, 128*1024)
	cw := csv.NewWriter(bw)
	if err := cw.Write(ds.Headers); err != nil {
		return err
	}
	for _, rowIdx := range indices {
		if rowIdx >= 0 && rowIdx < len(ds.Rows) {
			if err := cw.Write(ds.Rows[rowIdx]); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return err
	}
	return bw.Flush()
}

// ResolveDefaultCSVPath finds a startup CSV from CLI arguments or default fixture paths.
func ResolveDefaultCSVPath(args []string) string {
	if len(args) > 1 && strings.TrimSpace(args[1]) != "" {
		return args[1]
	}

	candidates := []string{
		filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv"),
		filepath.Join("fixtures", "sample_50k.csv"),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "..", "..", "fixtures", "sample_50k.csv"),
			filepath.Join(exeDir, "fixtures", "sample_50k.csv"),
		)
	}

	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// formatInt formats non-negative integers with comma thousands separators.
func formatInt(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
