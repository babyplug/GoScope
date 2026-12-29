package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type state uint8

const (
	missing state = iota
	null
	present
)

type stock struct {
	State state
	Units int64
}

// A missing field never calls this method. Each decode starts from fresh rows.
func (s *stock) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*s = stock{State: null}
		return nil
	}
	n, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return fmt.Errorf("stock: %w", err)
	}
	*s = stock{present, n}
	return nil
}

type product struct {
	ID    int64
	SKU   string
	Stock stock
}

type typedRow struct {
	ID    *int64  `json:"id"`
	SKU   *string `json:"sku"`
	Stock stock   `json:"stock"`
}

func (r typedRow) project() (product, error) {
	if r.ID == nil || r.SKU == nil {
		return product{}, errors.New("id and sku are required and cannot be null")
	}
	return product{*r.ID, *r.SKU, r.Stock}, nil
}

// A common output contract, including rejection of null instead of an array.
// Never return partial business results on a bad row.
func project[T any](rows []T, convert func(T) (product, error)) ([]product, error) {
	if rows == nil {
		return nil, errors.New("expected product array")
	}
	out := make([]product, len(rows))
	for i, row := range rows {
		p, err := convert(row)
		if err != nil {
			return nil, fmt.Errorf("product[%d]: %w", i, err)
		}
		out[i] = p
	}
	return out, nil
}

func decodeStruct(data []byte) ([]product, error) {
	var rows []typedRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	return project(rows, typedRow.project)
}

func integer(v any) (int64, error) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, errors.New("expected JSON integer")
	}
	return n.Int64()
}

func mapProduct(row map[string]any) (product, error) {
	id, err := integer(row["id"])
	if err != nil {
		return product{}, fmt.Errorf("id: %w", err)
	}
	sku, ok := row["sku"].(string)
	if !ok {
		return product{}, errors.New("expected string sku")
	}
	p := product{ID: id, SKU: sku}
	if v, exists := row["stock"]; exists {
		if v == nil {
			p.Stock.State = null
		} else {
			units, err := integer(v)
			if err != nil {
				return product{}, fmt.Errorf("stock: %w", err)
			}
			p.Stock = stock{present, units}
		}
	}
	return p, nil
}

func decodeMap(data []byte) ([]product, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var rows []map[string]any
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	// Decode reads just one value. Reject trailing values and malformed suffixes.
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, errors.New("trailing data after product array")
	}
	return project(rows, mapProduct)
}

type rawRow struct {
	ID    json.RawMessage `json:"id"`
	SKU   json.RawMessage `json:"sku"`
	Stock json.RawMessage `json:"stock"`
}

func (r rawRow) project() (product, error) {
	var row typedRow
	if err := json.Unmarshal(r.ID, &row.ID); err != nil {
		return product{}, fmt.Errorf("id: %w", err)
	}
	if err := json.Unmarshal(r.SKU, &row.SKU); err != nil {
		return product{}, fmt.Errorf("sku: %w", err)
	}
	if r.Stock != nil {
		if err := json.Unmarshal(r.Stock, &row.Stock); err != nil {
			return product{}, err
		}
	}
	return row.project()
}

func decodeRaw(data []byte) ([]product, error) {
	var rows []rawRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	return project(rows, rawRow.project)
}

var methods = []struct {
	name   string
	decode func([]byte) ([]product, error)
}{
	{"struct", decodeStruct}, {"map", decodeMap}, {"raw", decodeRaw},
}
