package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Dataset holds a loaded CSV table and precomputed indexes for fast filtering and sorting.
type Dataset struct {
	Name          string
	Path          string
	Headers       []string
	Rows          [][]string
	SearchBlob    []string
	IsNumeric     []bool
	NumValues     [][]float64
	FilterCol     int
	FilterColName string
	FilterValues  []string
	DefaultWidths []float32
}

// LoadCSVFile reads and indexes a local CSV file from disk.
func LoadCSVFile(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return LoadCSV(f, filepath.Base(path), path)
}

// LoadCSV parses CSV records from r and builds search, numeric, and categorical indexes.
func LoadCSV(r io.Reader, name, path string) (*Dataset, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.ReuseRecord = false

	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) == 0 {
		return &Dataset{
			Name:      name,
			Path:      path,
			FilterCol: -1,
		}, nil
	}

	headers := make([]string, len(records[0]))
	for i, h := range records[0] {
		h = strings.TrimSpace(h)
		if i == 0 {
			h = strings.TrimPrefix(h, "\uFEFF")
		}
		if h == "" {
			h = fmt.Sprintf("col_%d", i+1)
		}
		headers[i] = h
	}

	numCols := len(headers)
	rawRows := records[1:]
	rows := make([][]string, len(rawRows))
	searchBlob := make([]string, len(rawRows))

	for i, rec := range rawRows {
		row := make([]string, numCols)
		for c := 0; c < numCols && c < len(rec); c++ {
			row[c] = rec[c]
		}
		rows[i] = row
		searchBlob[i] = strings.ToLower(strings.Join(row, "\x00"))
	}

	// Detect numeric columns and cache parsed float64 values.
	isNumeric := make([]bool, numCols)
	numValues := make([][]float64, numCols)

	for c := 0; c < numCols; c++ {
		nonEmpty := 0
		parsed := 0
		sampleLimit := len(rows)
		if sampleLimit > 2000 {
			sampleLimit = 2000
		}
		for i := 0; i < sampleLimit; i++ {
			v := strings.TrimSpace(rows[i][c])
			if v == "" {
				continue
			}
			nonEmpty++
			if _, err := parseNumeric(v); err == nil {
				parsed++
			}
		}
		if nonEmpty > 0 && float64(parsed)/float64(nonEmpty) >= 0.9 {
			isNumeric[c] = true
			vals := make([]float64, len(rows))
			for i := 0; i < len(rows); i++ {
				v := strings.TrimSpace(rows[i][c])
				if v == "" {
					vals[i] = math.NaN()
					continue
				}
				if f, err := parseNumeric(v); err == nil {
					vals[i] = f
				} else {
					vals[i] = math.NaN()
				}
			}
			numValues[c] = vals
		}
	}

	// Detect categorical filter column (prefer "status", otherwise low-cardinality text column).
	filterCol := -1
	var filterVals []string
	for c, h := range headers {
		if strings.EqualFold(h, "status") {
			filterCol = c
			break
		}
	}
	if filterCol >= 0 {
		filterVals = collectUniqueValues(rows, filterCol, 24)
	} else {
		for c := 0; c < numCols; c++ {
			if isNumeric[c] {
				continue
			}
			vals := collectUniqueValues(rows, c, 12)
			if len(vals) >= 2 && len(vals) <= 10 {
				filterCol = c
				filterVals = vals
				break
			}
		}
	}

	filterColName := ""
	if filterCol >= 0 {
		filterColName = headers[filterCol]
	}

	// Estimate sensible starting column widths (in Dp).
	defaultWidths := make([]float32, numCols)
	sampleRows := len(rows)
	if sampleRows > 300 {
		sampleRows = 300
	}
	for c, h := range headers {
		maxLen := len(h) + 3 // room for sort indicator
		for i := 0; i < sampleRows; i++ {
			if n := len(rows[i][c]); n > maxLen {
				maxLen = n
			}
		}
		w := float32(maxLen)*7.6 + 26
		if w < 90 {
			w = 90
		}
		if w > 250 {
			w = 250
		}
		if strings.EqualFold(h, "status") && w < 106 {
			w = 106
		}
		defaultWidths[c] = w
	}

	return &Dataset{
		Name:          name,
		Path:          path,
		Headers:       headers,
		Rows:          rows,
		SearchBlob:    searchBlob,
		IsNumeric:     isNumeric,
		NumValues:     numValues,
		FilterCol:     filterCol,
		FilterColName: filterColName,
		FilterValues:  filterVals,
		DefaultWidths: defaultWidths,
	}, nil
}

func parseNumeric(s string) (float64, error) {
	cleaned := strings.TrimPrefix(s, "$")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	return strconv.ParseFloat(cleaned, 64)
}

func collectUniqueValues(rows [][]string, col int, capLimit int) []string {
	seen := make(map[string]struct{}, 16)
	for _, r := range rows {
		v := strings.TrimSpace(r[col])
		if v == "" {
			continue
		}
		if _, ok := seen[v]; !ok {
			if len(seen) >= capLimit {
				return nil
			}
			seen[v] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	vals := make([]string, 0, len(seen))
	for k := range seen {
		vals = append(vals, k)
	}
	slices.Sort(vals)
	return vals
}

// FindDefaultCSV looks for the benchmark fixture relative to CWD or executable path.
func FindDefaultCSV() string {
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

// FilterAndSort returns the matching row indexes in sorted order.
func FilterAndSort(ds *Dataset, query string, statusFilter string, sortCol int, sortAsc bool) []int {
	if ds == nil || len(ds.Rows) == 0 {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	useStatus := ds.FilterCol >= 0 && statusFilter != "" && statusFilter != "All"

	indices := make([]int, 0, len(ds.Rows))
	for i := range ds.Rows {
		if useStatus && strings.TrimSpace(ds.Rows[i][ds.FilterCol]) != statusFilter {
			continue
		}
		if q != "" && !strings.Contains(ds.SearchBlob[i], q) {
			continue
		}
		indices = append(indices, i)
	}

	if sortCol >= 0 && sortCol < len(ds.Headers) {
		if ds.IsNumeric[sortCol] && len(ds.NumValues[sortCol]) == len(ds.Rows) {
			nums := ds.NumValues[sortCol]
			slices.SortFunc(indices, func(a, b int) int {
				va, vb := nums[a], nums[b]
				aNaN, bNaN := math.IsNaN(va), math.IsNaN(vb)
				if aNaN && bNaN {
					return a - b
				}
				if aNaN {
					return 1
				}
				if bNaN {
					return -1
				}
				if va < vb {
					if sortAsc {
						return -1
					}
					return 1
				}
				if va > vb {
					if sortAsc {
						return 1
					}
					return -1
				}
				return a - b
			})
		} else {
			rows := ds.Rows
			slices.SortFunc(indices, func(a, b int) int {
				sa := rows[a][sortCol]
				sb := rows[b][sortCol]
				cmp := strings.Compare(strings.ToLower(sa), strings.ToLower(sb))
				if cmp == 0 {
					cmp = strings.Compare(sa, sb)
				}
				if cmp == 0 {
					return a - b
				}
				if !sortAsc {
					return -cmp
				}
				return cmp
			})
		}
	}

	return indices
}

// ExportCSV writes the dataset headers and selected row indices in CSV format.
func ExportCSV(w io.Writer, ds *Dataset, indices []int) error {
	if ds == nil {
		return fmt.Errorf("no dataset loaded")
	}
	cw := csv.NewWriter(w)
	if err := cw.Write(ds.Headers); err != nil {
		return err
	}
	for _, idx := range indices {
		if idx < 0 || idx >= len(ds.Rows) {
			continue
		}
		if err := cw.Write(ds.Rows[idx]); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// FormatInt formats an integer with comma thousands separators.
func FormatInt(n int) string {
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
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
