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

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnMeta holds inferred metadata and initial table sizing for a CSV column.
type ColumnMeta struct {
	Name      string
	IsNumeric bool
	Width     float32
	MinWidth  float32
	Align     s.Alignment
}

// Dataset represents a loaded CSV file with precomputed search and numeric sort indices.
type Dataset struct {
	Path          string
	FileName      string
	Headers       []string
	Columns       []ColumnMeta
	Rows          [][]string
	SearchIndex   []string
	NumericCols   [][]float64
	FilterCol     int
	FilterColName string
	FilterOptions []string
	StatusCol     int
}

// EmptyDataset returns a valid empty dataset before any file is loaded.
func EmptyDataset() *Dataset {
	return &Dataset{
		FilterCol:     -1,
		StatusCol:     -1,
		FilterOptions: []string{"All"},
	}
}

// LoadCSV reads a CSV file from disk and builds search and sort indices.
func LoadCSV(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return ParseCSV(f, path)
}

// ParseCSV parses CSV data from r and returns an indexed Dataset.
func ParseCSV(r io.Reader, path string) (*Dataset, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.ReuseRecord = false

	headers, err := cr.Read()
	if err == io.EOF {
		return EmptyDataset(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(headers) > 0 {
		headers[0] = strings.TrimPrefix(headers[0], "\uFEFF")
	}
	colCount := len(headers)
	for i := range headers {
		headers[i] = strings.TrimSpace(headers[i])
		if headers[i] == "" {
			headers[i] = fmt.Sprintf("Column %d", i+1)
		}
	}

	var rows [][]string
	var searchIdx []string
	var sb strings.Builder

	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", len(rows)+1, err)
		}
		if len(rec) < colCount {
			padded := make([]string, colCount)
			copy(padded, rec)
			rec = padded
		} else if len(rec) > colCount {
			rec = rec[:colCount]
		}
		rows = append(rows, rec)

		sb.Reset()
		for i, cell := range rec {
			if i > 0 {
				sb.WriteByte(0x1f)
			}
			sb.WriteString(strings.ToLower(cell))
		}
		searchIdx = append(searchIdx, sb.String())
	}

	absPath := path
	if p, err := filepath.Abs(path); err == nil {
		absPath = p
	}

	ds := &Dataset{
		Path:          absPath,
		FileName:      filepath.Base(path),
		Headers:       headers,
		Columns:       make([]ColumnMeta, colCount),
		Rows:          rows,
		SearchIndex:   searchIdx,
		NumericCols:   make([][]float64, colCount),
		FilterCol:     -1,
		StatusCol:     -1,
		FilterOptions: []string{"All"},
	}

	sampleLimit := min(len(rows), 500)
	for c := 0; c < colCount; c++ {
		nonEmpty := 0
		numericOK := 0
		maxChars := len(headers[c])

		for rIdx := 0; rIdx < sampleLimit; rIdx++ {
			v := strings.TrimSpace(rows[rIdx][c])
			if len(v) > maxChars {
				maxChars = len(v)
			}
			if v == "" {
				continue
			}
			nonEmpty++
			if _, ok := parseNumeric(v); ok {
				numericOK++
			}
		}

		isNum := nonEmpty > 0 && numericOK*100 >= nonEmpty*95
		if isNum {
			nums := make([]float64, len(rows))
			for rIdx := range rows {
				if v, ok := parseNumeric(rows[rIdx][c]); ok {
					nums[rIdx] = v
				} else {
					nums[rIdx] = math.NaN()
				}
			}
			ds.NumericCols[c] = nums
		}

		valW := float32(maxChars)*6.8 + 34
		hdrW := float32(len(headers[c]))*7.6 + 36
		width := max(valW, hdrW)
		if width < 82 {
			width = 82
		}
		if width > 220 {
			width = 220
		}
		align := s.Start
		if c == 0 && width < 108 {
			width = 108
		}
		if isNum {
			align = s.End
			if width < 112 {
				width = 112
			}
		}
		if strings.EqualFold(headers[c], "status") {
			ds.StatusCol = c
			if width < 94 {
				width = 94
			}
		}
		minW := float32(72)
		// Let the final non-numeric column flex to fill remaining table width.
		if c == colCount-1 && colCount <= 12 && !isNum {
			minW = max(width, 180)
			width = 0
		}
		ds.Columns[c] = ColumnMeta{
			Name:      headers[c],
			IsNumeric: isNum,
			Width:     width,
			MinWidth:  minW,
			Align:     align,
		}
	}

	// Choose categorical filter column: prefer "status", otherwise first low-cardinality text column.
	detectCategorical := func(c int) ([]string, bool) {
		if ds.Columns[c].IsNumeric {
			return nil, false
		}
		seen := make(map[string]struct{}, 16)
		for rIdx := range rows {
			v := strings.TrimSpace(rows[rIdx][c])
			if v == "" {
				continue
			}
			if _, ok := seen[v]; !ok {
				if len(seen) >= 16 {
					return nil, false
				}
				seen[v] = struct{}{}
			}
		}
		if len(seen) < 2 {
			return nil, false
		}
		vals := make([]string, 0, len(seen))
		for k := range seen {
			vals = append(vals, k)
		}
		slices.Sort(vals)
		return vals, true
	}

	if ds.StatusCol >= 0 {
		if vals, ok := detectCategorical(ds.StatusCol); ok {
			ds.FilterCol = ds.StatusCol
			ds.FilterColName = ds.Headers[ds.StatusCol]
			ds.FilterOptions = append([]string{"All"}, vals...)
		}
	}
	if ds.FilterCol < 0 {
		for c := 0; c < colCount; c++ {
			if vals, ok := detectCategorical(c); ok {
				ds.FilterCol = c
				ds.FilterColName = ds.Headers[c]
				ds.FilterOptions = append([]string{"All"}, vals...)
				break
			}
		}
	}

	return ds, nil
}

func parseNumeric(raw string) (float64, bool) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return 0, false
	}
	for _, sym := range []string{"$", "€", "£"} {
		if strings.HasPrefix(v, sym) {
			v = strings.TrimSpace(strings.TrimPrefix(v, sym))
			break
		}
	}
	if strings.IndexByte(v, ',') >= 0 {
		v = strings.ReplaceAll(v, ",", "")
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// FilterAndSort returns the row indices matching query and filterVal, sorted by order.
func FilterAndSort(ds *Dataset, query string, filterVal string, order ui.SortOrder) []int {
	if ds == nil || len(ds.Rows) == 0 {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	useFilter := ds.FilterCol >= 0 && filterVal != "" && filterVal != "All"

	out := make([]int, 0, len(ds.Rows))
	if q == "" && !useFilter {
		out = out[:len(ds.Rows)]
		for i := range out {
			out[i] = i
		}
	} else {
		fCol := ds.FilterCol
		for i := range ds.Rows {
			if useFilter && strings.TrimSpace(ds.Rows[i][fCol]) != filterVal {
				continue
			}
			if q != "" && !strings.Contains(ds.SearchIndex[i], q) {
				continue
			}
			out = append(out, i)
		}
	}

	if order.Column == "" || len(out) < 2 {
		return out
	}

	colIdx := -1
	for i, h := range ds.Headers {
		if h == order.Column {
			colIdx = i
			break
		}
	}
	if colIdx < 0 {
		return out
	}

	desc := order.Descending
	if ds.Columns[colIdx].IsNumeric && ds.NumericCols[colIdx] != nil {
		nums := ds.NumericCols[colIdx]
		slices.SortFunc(out, func(a, b int) int {
			na, nb := nums[a], nums[b]
			aNaN, bNaN := math.IsNaN(na), math.IsNaN(nb)
			if aNaN || bNaN {
				if aNaN && bNaN {
					return a - b
				}
				if aNaN {
					return 1
				}
				return -1
			}
			var cmp int
			if na < nb {
				cmp = -1
			} else if na > nb {
				cmp = 1
			}
			if cmp == 0 {
				return a - b
			}
			if desc {
				return -cmp
			}
			return cmp
		})
	} else {
		rows := ds.Rows
		slices.SortFunc(out, func(a, b int) int {
			cmp := compareFoldASCII(rows[a][colIdx], rows[b][colIdx])
			if cmp == 0 {
				return a - b
			}
			if desc {
				return -cmp
			}
			return cmp
		})
	}

	return out
}

func compareFoldASCII(a, b string) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

// ExportCSV writes the dataset headers and specified row indices to path.
func ExportCSV(path string, ds *Dataset, rowIndices []int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(ds.Headers); err != nil {
		return err
	}
	for _, idx := range rowIndices {
		if idx >= 0 && idx < len(ds.Rows) {
			if err := w.Write(ds.Rows[idx]); err != nil {
				return err
			}
		}
	}
	w.Flush()
	return w.Error()
}

// FormatInt formats a non-negative integer with thousands separators.
func FormatInt(n int) string {
	if n < 0 {
		return "-" + FormatInt(-n)
	}
	str := strconv.Itoa(n)
	if len(str) <= 3 {
		return str
	}
	var b strings.Builder
	rem := len(str) % 3
	if rem == 0 {
		rem = 3
	}
	b.WriteString(str[:rem])
	for i := rem; i < len(str); i += 3 {
		b.WriteByte(',')
		b.WriteString(str[i : i+3])
	}
	return b.String()
}

// DefaultFixturePath finds fixtures/sample_50k.csv relative to CWD or executable.
func DefaultFixturePath() string {
	candidates := []string{
		filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv"),
		filepath.Join("fixtures", "sample_50k.csv"),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "..", "..", "fixtures", "sample_50k.csv"),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}
