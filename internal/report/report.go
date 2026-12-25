package report

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("report: invalid argument")

type Record struct {
	SKU        string
	Qty        int
	PriceCents int // unit price
}

type recordExport struct {
	SKU        string `json:"sku"`
	Qty        int    `json:"qty"`
	PriceCents int    `json:"price_cents"`
	LineCents  int    `json:"line_cents"`
}

type Exporter interface {
	Name() string
	Export(records []Record) ([]byte, error)
}

type JSONExporter struct{}

type CSVExporter struct {
	Comma rune
}

func CommaOf(e Exporter) (rune, bool) {
	if c, ok := e.(CSVExporter); ok {
		if c.Comma == 0 {
			return ',', true
		}
		return c.Comma, true
	}
	return 0, false
}

func (r Record) toExport() (recordExport, error) {
	if r.PriceCents < 0 {
		return recordExport{}, fmt.Errorf("price cents %d: %w", r.PriceCents, ErrInvalid)
	}
	if r.Qty < 0 {
		return recordExport{}, fmt.Errorf("qty %d: %w", r.Qty, ErrInvalid)
	}
	r.SKU = strings.TrimSpace(r.SKU)
	if r.SKU == "" {
		return recordExport{}, fmt.Errorf("sku %s: %w", r.SKU, ErrInvalid)
	}
	return recordExport{SKU: r.SKU, Qty: r.Qty, PriceCents: r.PriceCents, LineCents: r.Qty * r.PriceCents}, nil
}

func (JSONExporter) Name() string {
	return "json"
}

func (JSONExporter) Export(records []Record) ([]byte, error) {
	exp := make([]recordExport, 0, len(records))
	for _, r := range records {
		re, err := r.toExport()
		if err != nil {
			return nil, fmt.Errorf("report export: %w", err)
		}
		exp = append(exp, re)
	}
	data, err := json.Marshal(exp)
	if err != nil {
		return nil, fmt.Errorf("report export: %w", err)
	}
	return data, nil
}

func (CSVExporter) Name() string {
	return "csv"
}

func (e CSVExporter) Export(records []Record) ([]byte, error) {
	exp := make([]recordExport, 0, len(records))
	for _, r := range records {
		re, err := r.toExport()
		if err != nil {
			return nil, fmt.Errorf("report export: %w", err)
		}
		exp = append(exp, re)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if e.Comma != 0 {
		w.Comma = e.Comma
	}
	if err := w.Write([]string{"sku", "qty", "price_cents", "line_cents"}); err != nil {
		return nil, fmt.Errorf("report export: %w", err)
	}
	for _, re := range exp {
		err := w.Write([]string{re.SKU, strconv.Itoa(re.Qty), strconv.Itoa(re.PriceCents), strconv.Itoa(re.LineCents)})
		if err != nil {
			return nil, fmt.Errorf("report export: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("report export: %w", err)
	}
	return buf.Bytes(), nil
}

// RenderAll runs every exporter. Keys are exporter names.
func RenderAll(records []Record, exporters []Exporter) (map[string][]byte, error) {
	out := make(map[string][]byte)
	for _, e := range exporters {
		if _, ok := out[e.Name()]; ok {
			return nil, fmt.Errorf("report: duplicate exporter name %q", e.Name())
		}
		b, err := e.Export(records)
		if err != nil {
			return nil, err
		}
		out[e.Name()] = b
	}
	return out, nil
}
