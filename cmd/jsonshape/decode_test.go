package main

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"sync"
	"testing"
)

func TestBusinessFields(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        []product
	}{
		{"empty", " [] \n", []product{}},
		{"states", `[
   {"id":9007199254740993,"sku":"missing"},
   {"id":9223372036854775807,"sku":"null","stock": null},
   {"id":0,"sku":"","stock":0},
   {"id":-9223372036854775808,"sku":"\u0e01","stock":9007199254740993},
   {"stock":-9223372036854775808,"sku":"min","id":9223372036854775806},
   {"sku":"max","stock":9223372036854775807,"id":9007199254740992}
  ]`, []product{
			{9007199254740993, "missing", stock{State: missing}},
			{math.MaxInt64, "null", stock{State: null}},
			{0, "", stock{present, 0}},
			{math.MinInt64, "ก", stock{present, 9007199254740993}},
			{math.MaxInt64 - 1, "min", stock{present, math.MinInt64}},
			{9007199254740992, "max", stock{present, math.MaxInt64}},
		}},
		{"unchecked details", `[{"id":1,"details":[1e999,{"id":"ignored"}],"sku":"A"}]`, []product{{1, "A", stock{}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, m := range methods {
				input := []byte(tc.input)
				got, err := m.decode(input)
				if string(input) != tc.input {
					t.Fatalf("%s changed input", m.name)
				}
				clear(input)
				if err != nil || got == nil || !slices.Equal(got, tc.want) {
					t.Errorf("%s got %+v, %v, want %+v", m.name, got, err, tc.want)
				}
			}
		})
	}
}

func TestRejectWholeBatch(t *testing.T) {
	for _, input := range []string{
		"", "null", "{}", "[null]", "[[]]", "[1]", "[", "[] {}", "[] x", "[] null",
		`[{"sku":"x"}]`, `[{"sku":"x","id":null}]`, `[{"id":1}]`, `[{"id":1,"sku":null}]`,
		`[{"id":1,"sku":3}]`, `[{"id":true,"sku":"x"}]`, `[{"id":"1","sku":"x"}]`,
		`[{"id":1.5,"sku":"x"}]`, `[{"id":1e2,"sku":"x"}]`,
		`[{"id":9223372036854775808,"sku":"x"}]`, `[{"id":-9223372036854775809,"sku":"x"}]`,
		`[{"id":1,"sku":"x","stock":"0"}]`, `[{"id":1,"sku":"x","stock":false}]`,
		`[{"id":1,"sku":"x","stock":{}}]`, `[{"id":1,"sku":"x","stock":0.0}]`,
		`[{"id":1,"sku":"x","stock":1e0}]`, `[{"id":1,"sku":"x","stock":9223372036854775808}]`,
		`[{"id":1,"sku":"x","details":{"ignored":[1,]}}]`,
		`[{"id":1,"sku":"ok"},{"id":2,"sku":"bad","stock":[]}]`,
	} {
		for _, m := range methods {
			if got, err := m.decode([]byte(input)); err == nil || got != nil {
				t.Errorf("%s accepted %q or returned partial data: %v, %v", m.name, input, got, err)
			}
		}
	}
}

func TestRawOwnsBytes(t *testing.T) {
	input := []byte(`[{"id":9007199254740993,"sku":"A","stock":null},{"id":2,"sku":"B"}]`)
	var rows []rawRow
	if err := json.Unmarshal(input, &rows); err != nil {
		t.Fatal(err)
	}
	clear(input)
	if len(rows) != 2 || string(rows[0].ID) != "9007199254740993" || string(rows[0].SKU) != `"A"` || string(rows[0].Stock) != "null" || rows[1].Stock != nil {
		t.Fatalf("unexpected raw fields: %+v", rows)
	}
}

func TestSharedFixture(t *testing.T) {
	data, want, err := fixture()
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := fixture()
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("fixture changed", err)
	}
	var wg sync.WaitGroup
	for range 2 {
		for _, m := range methods {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := m.decode(data)
				if err != nil || !slices.Equal(got, want) {
					t.Errorf("%s mismatch, err=%v", m.name, err)
					return
				}
				got[0].SKU = "changed"
			}()
		}
	}
	wg.Wait()
	if !bytes.Equal(data, again) {
		t.Fatal("shared input changed")
	}
}
