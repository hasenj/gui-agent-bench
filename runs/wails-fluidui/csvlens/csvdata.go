package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// CSVDataset holds a loaded CSV file and precomputed metadata for fast
// filtering, numeric-aware sorting, and categorical faceting.
type CSVDataset struct {
	Path          string
	FileName      string
	Headers       []string
	Rows          [][]string
	RowSearch     []string    // precomputed lowercase joined row for fast substring search
	NumericCols   []bool      // true when non-empty values in column parse as float64
	NumericValues [][]float64 // parallel parsed floats for numeric columns (NaN if unparseable)
	FilterCol     int         // index of categorical filter column (-1 if none)
	FilterColName string
	FilterValues  []string // sorted unique values for FilterCol
}

// SortState describes the active column sort.
type SortState struct {
	Column     int // -1 for original CSV order
	Descending bool
}

// LoadCSVFile parses a local CSV file into a CSVDataset.
func LoadCSVFile(path string) (*CSVDataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}
	ds, err := ParseCSV(f, absPath)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	return ds, nil
}

// ParseCSV reads CSV records from r and builds indexes for fast search and sort.
func ParseCSV(r io.Reader, path string) (*CSVDataset, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	// Strip UTF-8 BOM if present.
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	cr := csv.NewReader(bytes.NewReader(raw))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true

	records, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return &CSVDataset{
			Path:      path,
			FileName:  filepath.Base(path),
			FilterCol: -1,
		}, nil
	}

	headers := make([]string, len(records[0]))
	for i, h := range records[0] {
		h = strings.TrimSpace(h)
		if h == "" {
			h = fmt.Sprintf("column_%d", i+1)
		}
		headers[i] = h
	}
	colCount := len(headers)

	dataRows := records[1:]
	rows := make([][]string, len(dataRows))
	rowSearch := make([]string, len(dataRows))

	// Track numeric column candidacy while scanning all rows.
	nonEmptyCount := make([]int, colCount)
	numericOK := make([]bool, colCount)
	for c := range numericOK {
		numericOK[c] = true
	}

	var searchBuf strings.Builder
	for i, rec := range dataRows {
		row := make([]string, colCount)
		searchBuf.Reset()
		for c := 0; c < colCount; c++ {
			var v string
			if c < len(rec) {
				v = rec[c]
			}
			row[c] = v
			if c > 0 {
				searchBuf.WriteByte('\x00')
			}
			searchBuf.WriteString(v)

			if numericOK[c] {
				trimmed := strings.TrimSpace(v)
				if trimmed != "" {
					nonEmptyCount[c]++
					if _, ok := parseNumericCell(trimmed); !ok {
						numericOK[c] = false
					}
				}
			}
		}
		rows[i] = row
		rowSearch[i] = strings.ToLower(searchBuf.String())
	}

	numCols := make([]bool, colCount)
	numVals := make([][]float64, colCount)
	for c := 0; c < colCount; c++ {
		if numericOK[c] && nonEmptyCount[c] > 0 {
			numCols[c] = true
			vals := make([]float64, len(rows))
			for i, row := range rows {
				if v, ok := parseNumericCell(strings.TrimSpace(row[c])); ok {
					vals[i] = v
				} else {
					vals[i] = math.NaN()
				}
			}
			numVals[c] = vals
		}
	}

	ds := &CSVDataset{
		Path:          path,
		FileName:      filepath.Base(path),
		Headers:       headers,
		Rows:          rows,
		RowSearch:     rowSearch,
		NumericCols:   numCols,
		NumericValues: numVals,
		FilterCol:     -1,
	}
	ds.detectFilterColumn()
	return ds, nil
}

func parseNumericCell(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	// Allow optional leading currency symbol or thousands separators.
	clean := s
	if clean[0] == '$' {
		clean = clean[1:]
	}
	if strings.ContainsRune(clean, ',') {
		clean = strings.ReplaceAll(clean, ",", "")
	}
	v, err := strconv.ParseFloat(clean, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// detectFilterColumn prefers a column named "status" (case-insensitive),
// otherwise picks the first non-numeric categorical column with 2..24 unique values.
func (ds *CSVDataset) detectFilterColumn() {
	if len(ds.Headers) == 0 || len(ds.Rows) == 0 {
		return
	}

	collectUnique := func(col int, maxUnique int) ([]string, bool) {
		seen := make(map[string]struct{}, 16)
		for _, row := range ds.Rows {
			v := strings.TrimSpace(row[col])
			if v == "" {
				continue
			}
			if _, exists := seen[v]; !exists {
				seen[v] = struct{}{}
				if len(seen) > maxUnique {
					return nil, false
				}
			}
		}
		if len(seen) == 0 {
			return nil, false
		}
		vals := make([]string, 0, len(seen))
		for v := range seen {
			vals = append(vals, v)
		}
		sort.Strings(vals)
		return vals, true
	}

	// First preference: a column named "status" (or containing "status").
	for c, h := range ds.Headers {
		if strings.EqualFold(h, "status") {
			if vals, ok := collectUnique(c, 50); ok {
				ds.FilterCol = c
				ds.FilterColName = h
				ds.FilterValues = vals
				return
			}
		}
	}

	// Fallback: first non-numeric column with a sensible number of categories.
	for c, h := range ds.Headers {
		if ds.NumericCols[c] {
			continue
		}
		if vals, ok := collectUnique(c, 24); ok && len(vals) >= 2 {
			ds.FilterCol = c
			ds.FilterColName = h
			ds.FilterValues = vals
			return
		}
	}
}

// FilterAndSort returns the row indices matching query and filterValue,
// ordered by sortState.
func (ds *CSVDataset) FilterAndSort(query, filterValue string, sortState SortState) []int {
	if ds == nil || len(ds.Rows) == 0 {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	useFilter := ds.FilterCol >= 0 && filterValue != "" && filterValue != "All"

	indices := make([]int, 0, len(ds.Rows))
	for i := range ds.Rows {
		if useFilter && strings.TrimSpace(ds.Rows[i][ds.FilterCol]) != filterValue {
			continue
		}
		if q != "" && !strings.Contains(ds.RowSearch[i], q) {
			continue
		}
		indices = append(indices, i)
	}

	if sortState.Column >= 0 && sortState.Column < len(ds.Headers) && len(indices) > 1 {
		col := sortState.Column
		desc := sortState.Descending
		if ds.NumericCols[col] {
			vals := ds.NumericValues[col]
			sort.SliceStable(indices, func(a, b int) bool {
				va, vb := vals[indices[a]], vals[indices[b]]
				aNaN, bNaN := math.IsNaN(va), math.IsNaN(vb)
				if aNaN || bNaN {
					if aNaN && bNaN {
						return false
					}
					return !aNaN // non-empty numeric values first
				}
				if va == vb {
					return false
				}
				if desc {
					return va > vb
				}
				return va < vb
			})
		} else {
			rows := ds.Rows
			sort.SliceStable(indices, func(a, b int) bool {
				sa, sb := rows[indices[a]][col], rows[indices[b]][col]
				if sa == sb {
					return false
				}
				cmp := strings.Compare(strings.ToLower(sa), strings.ToLower(sb))
				if cmp == 0 {
					cmp = strings.Compare(sa, sb)
				}
				if desc {
					return cmp > 0
				}
				return cmp < 0
			})
		}
	}

	return indices
}

// ExportFilteredCSV writes the dataset headers and the specified row indices to path.
func ExportFilteredCSV(path string, ds *CSVDataset, indices []int) error {
	if ds == nil {
		return fmt.Errorf("no dataset loaded")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(ds.Headers); err != nil {
		return err
	}
	for _, idx := range indices {
		if idx >= 0 && idx < len(ds.Rows) {
			if err := w.Write(ds.Rows[idx]); err != nil {
				return err
			}
		}
	}
	w.Flush()
	return w.Error()
}

// DefaultColumnWidths estimates readable initial widths for each column.
func (ds *CSVDataset) DefaultColumnWidths() []float64 {
	if ds == nil {
		return nil
	}
	widths := make([]float64, len(ds.Headers))
	sampleN := len(ds.Rows)
	if sampleN > 200 {
		sampleN = 200
	}
	for c, h := range ds.Headers {
		maxLen := len(h) + 3
		for r := 0; r < sampleN; r++ {
			if l := len(ds.Rows[r][c]); l > maxLen {
				maxLen = l
			}
		}
		charW := 7.6
		if c == 0 || ds.NumericCols[c] {
			charW = 8.4
		}
		w := float64(maxLen)*charW + 24
		if ds.NumericCols[c] && w < 104 {
			w = 104
		}
		if strings.EqualFold(h, "status") && w < 90 {
			w = 90
		}
		if w < 82 {
			w = 82
		}
		if w > 215 {
			w = 215
		}
		widths[c] = math.Round(w)
	}
	return widths
}

// ResolveDefaultCSVPath looks for the default 50k fixture CSV relative to the
// current working directory or executable directory.
func ResolveDefaultCSVPath() string {
	candidates := []string{
		filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv"),
		filepath.Join("fixtures", "sample_50k.csv"),
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "..", "..", "..", "fixtures", "sample_50k.csv"),
			filepath.Join(dir, "fixtures", "sample_50k.csv"),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// FormatIntWithCommas formats a non-negative integer with thousands separators.
func FormatIntWithCommas(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem == 0 {
		rem = 3
	}
	if neg {
		out.WriteByte('-')
	}
	out.WriteString(s[:rem])
	for i := rem; i < len(s); i += 3 {
		out.WriteByte(',')
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
