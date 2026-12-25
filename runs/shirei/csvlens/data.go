package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// CSVRow holds a single parsed row from a CSV file with precomputed search
// and numeric sort fields for responsive 50k+ row interaction.
type CSVRow struct {
	Index      int       // 1-based original row index (stable key)
	Fields     []string  // raw cell strings, padded/trimmed to len(Headers)
	Nums       []float64 // parsed float64 per column (NaN when non-numeric)
	SearchBlob string    // lowercased concatenation of fields for fast substring search
}

// ColumnMeta describes inferred metadata and layout hints for one CSV column.
type ColumnMeta struct {
	Name           string
	Numeric        bool
	IsStatus       bool
	IsMono         bool
	SuggestedWidth float32
}

// Dataset holds a loaded CSV file and its column metadata.
type Dataset struct {
	Path         string
	FileSize     int64
	LoadDuration time.Duration
	Headers      []string
	Columns      []ColumnMeta
	Rows         []*CSVRow
	RowByIndex   map[int]*CSVRow
	FilterCol    int      // -1 if no suitable categorical filter column exists
	FilterValues []string // sorted unique non-empty values for FilterCol
}

// LoadCSV parses a local CSV file into a Dataset with automatic numeric and
// categorical column detection.
func LoadCSV(path string) (*Dataset, error) {
	start := time.Now()
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(bufio.NewReaderSize(f, 256*1024))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	headers, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("CSV file is empty")
		}
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}
	if len(headers) == 0 {
		return nil, fmt.Errorf("CSV header has no columns")
	}

	// Strip UTF-8 BOM if present on the first column header.
	headers[0] = strings.TrimPrefix(headers[0], "\uFEFF")
	numCols := len(headers)
	for i := range headers {
		headers[i] = strings.TrimSpace(headers[i])
		if headers[i] == "" {
			headers[i] = fmt.Sprintf("column_%d", i+1)
		}
	}

	var rows []*CSVRow
	rowByIndex := make(map[int]*CSVRow, 1024)
	nonEmptyCount := make([]int, numCols)
	numericCount := make([]int, numCols)
	maxRuneLen := make([]int, numCols)
	for i, h := range headers {
		maxRuneLen[i] = len([]rune(h))
	}

	// Track unique values per column (capped at 32 so we don't blow memory on high-cardinality cols).
	const maxUniqueTrack = 32
	uniques := make([]map[string]struct{}, numCols)
	for i := range uniques {
		uniques[i] = make(map[string]struct{}, 16)
	}

	var blob strings.Builder
	idx := 0
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading CSV row %d: %w", idx+2, err)
		}
		idx++

		fields := make([]string, numCols)
		nums := make([]float64, numCols)
		blob.Reset()

		for c := 0; c < numCols; c++ {
			var v string
			if c < len(rec) {
				v = rec[c]
			}
			fields[c] = v

			if c > 0 {
				blob.WriteByte('\x00')
			}
			blob.WriteString(strings.ToLower(v))

			trimmed := strings.TrimSpace(v)
			if trimmed != "" {
				nonEmptyCount[c]++
				if fval, ok := parseNumericCell(trimmed); ok {
					nums[c] = fval
					numericCount[c]++
				} else {
					nums[c] = math.NaN()
				}
				if idx <= 300 {
					if rl := len([]rune(trimmed)); rl > maxRuneLen[c] {
						maxRuneLen[c] = rl
					}
				}
				if uniques[c] != nil {
					if _, exists := uniques[c][trimmed]; !exists {
						if len(uniques[c]) >= maxUniqueTrack {
							uniques[c] = nil // too high cardinality
						} else {
							uniques[c][trimmed] = struct{}{}
						}
					}
				}
			} else {
				nums[c] = math.NaN()
			}
		}

		row := &CSVRow{
			Index:      idx,
			Fields:     fields,
			Nums:       nums,
			SearchBlob: blob.String(),
		}
		rows = append(rows, row)
		rowByIndex[idx] = row
	}

	cols := make([]ColumnMeta, numCols)
	filterCol := -1
	fallbackFilterCol := -1

	for c, h := range headers {
		lower := strings.ToLower(h)
		isNumeric := nonEmptyCount[c] > 0 && float64(numericCount[c])/float64(nonEmptyCount[c]) >= 0.90
		isStatus := lower == "status" || strings.HasSuffix(lower, "_status")
		isMono := isNumeric || isMonoColumnName(lower)

		// Estimate comfortable initial column width in logical px.
		charW := float32(6.8)
		if isMono {
			charW = 7.4
		}
		w := float32(maxRuneLen[c])*charW + 20
		if isStatus {
			w = max(w, 94)
		}
		if w < 78 {
			w = 78
		}
		if w > 220 {
			w = 220
		}
		// Give trailing notes/description columns flexible room.
		if lower == "notes" || lower == "description" || lower == "comment" || lower == "comments" {
			w = 0 // flexible (Grow)
		}

		cols[c] = ColumnMeta{
			Name:           h,
			Numeric:        isNumeric,
			IsStatus:       isStatus,
			IsMono:         isMono,
			SuggestedWidth: w,
		}

		if uniques[c] != nil && len(uniques[c]) >= 2 && len(uniques[c]) <= 16 && !isNumeric {
			if lower == "status" {
				filterCol = c
			} else if isStatus && filterCol < 0 {
				filterCol = c
			} else if fallbackFilterCol < 0 {
				fallbackFilterCol = c
			}
		}
	}

	if filterCol < 0 {
		filterCol = fallbackFilterCol
	}

	var filterValues []string
	if filterCol >= 0 && uniques[filterCol] != nil {
		filterValues = make([]string, 0, len(uniques[filterCol]))
		for v := range uniques[filterCol] {
			filterValues = append(filterValues, v)
		}
		slices.Sort(filterValues)
	}

	return &Dataset{
		Path:         absPath,
		FileSize:     info.Size(),
		LoadDuration: time.Since(start),
		Headers:      headers,
		Columns:      cols,
		Rows:         rows,
		RowByIndex:   rowByIndex,
		FilterCol:    filterCol,
		FilterValues: filterValues,
	}, nil
}

func parseNumericCell(s string) (float64, bool) {
	// Strip common numeric formatting (leading $, commas, trailing %).
	clean := s
	if strings.HasPrefix(clean, "$") {
		clean = clean[1:]
	} else if strings.HasPrefix(clean, "-$") {
		clean = "-" + clean[2:]
	}
	if strings.HasSuffix(clean, "%") {
		clean = clean[:len(clean)-1]
	}
	if strings.ContainsRune(clean, ',') {
		clean = strings.ReplaceAll(clean, ",", "")
	}
	if clean == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(clean, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func isMonoColumnName(lower string) bool {
	if lower == "id" || strings.HasSuffix(lower, "_id") {
		return true
	}
	for _, kw := range []string{"time", "date", "uuid", "sku", "code", "hash", "ip", "port", "amount", "price", "total", "usd", "count", "qty"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// FilterRows returns all rows matching both the optional case-insensitive
// substring query (across all columns) and the optional categorical filter.
func FilterRows(ds *Dataset, query string, filterVal string) []*CSVRow {
	if ds == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	hasStatus := filterVal != "" && ds.FilterCol >= 0 && ds.FilterCol < len(ds.Headers)
	if q == "" && !hasStatus {
		return ds.Rows
	}

	out := make([]*CSVRow, 0, min(len(ds.Rows), 1024))
	fcol := ds.FilterCol
	for _, r := range ds.Rows {
		if hasStatus && strings.TrimSpace(r.Fields[fcol]) != filterVal {
			continue
		}
		if q != "" && !strings.Contains(r.SearchBlob, q) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// SortRows returns a sorted copy of rows by the given column index and direction.
// Numeric columns sort numerically (with non-numeric/empty values placed last).
func SortRows(rows []*CSVRow, ds *Dataset, col int, desc bool) []*CSVRow {
	if ds == nil || col < 0 || col >= len(ds.Columns) || len(rows) <= 1 {
		return rows
	}
	out := make([]*CSVRow, len(rows))
	copy(out, rows)

	isNum := ds.Columns[col].Numeric
	slices.SortStableFunc(out, func(a, b *CSVRow) int {
		var cmp int
		if isNum {
			cmp = compareNumeric(a.Nums[col], b.Nums[col], a.Fields[col], b.Fields[col])
		} else {
			cmp = compareFoldASCII(a.Fields[col], b.Fields[col])
		}
		if desc {
			return -cmp
		}
		return cmp
	})
	return out
}

func compareNumeric(va, vb float64, sa, sb string) int {
	aNaN := math.IsNaN(va)
	bNaN := math.IsNaN(vb)
	switch {
	case aNaN && bNaN:
		return compareFoldASCII(sa, sb)
	case aNaN:
		return 1
	case bNaN:
		return -1
	case va < vb:
		return -1
	case va > vb:
		return 1
	default:
		return 0
	}
}

// compareFoldASCII performs fast allocation-free case-insensitive comparison
// for ASCII strings, falling back to strings.ToLower when non-ASCII bytes appear.
func compareFoldASCII(a, b string) int {
	na, nb := len(a), len(b)
	n := min(na, nb)
	for i := 0; i < n; i++ {
		ca, cb := a[i], b[i]
		if ca >= 0x80 || cb >= 0x80 {
			la := strings.ToLower(a)
			lb := strings.ToLower(b)
			if la < lb {
				return -1
			}
			if la > lb {
				return 1
			}
			return 0
		}
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca < cb {
			return -1
		}
		if ca > cb {
			return 1
		}
	}
	if na < nb {
		return -1
	}
	if na > nb {
		return 1
	}
	return 0
}

// ExportCSV writes headers and rows to path in standard RFC 4180 CSV format.
func ExportCSV(path string, headers []string, rows []*CSVRow) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	bw := bufio.NewWriterSize(f, 256*1024)
	w := csv.NewWriter(bw)
	if err := w.Write(headers); err != nil {
		f.Close()
		return err
	}
	for _, r := range rows {
		if err := w.Write(r.Fields); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	if err := bw.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// RowToJSON formats a single row as pretty-printed JSON for clipboard copy.
func RowToJSON(headers []string, row *CSVRow) string {
	if row == nil {
		return "{}"
	}
	m := make(map[string]string, len(headers))
	for i, h := range headers {
		if i < len(row.Fields) {
			m[h] = row.Fields[i]
		}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

// FormatInt formats a non-negative integer with thousands separators (e.g. 50,000).
func FormatInt(n int) string {
	if n < 0 {
		return "-" + FormatInt(-n)
	}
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

// FormatBytes formats a byte count into a human-readable string.
func FormatBytes(b int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.2f GB", float64(b)/gb)
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/mb)
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}
