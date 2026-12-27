package main

import (
	"encoding/json"
	"reflect"
	"slices"
	"sync"
	"testing"
)

const (
	missing   = `{}`
	cleared   = `{"tags":null}`
	empty     = `{"tags":[]}`
	populated = `{"tags":["new"]}`
	initial   = `{"tags":["old"]}`
)

func TestRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		input         string
		simple, aware observation
	}{
		{missing, observation{"null", "keep", initial, missing, initial}, observation{"missing", "keep", initial, missing, initial}},
		{cleared, observation{"null", "keep", initial, missing, initial}, observation{"null", "clear", cleared, cleared, cleared}},
		{empty, observation{"[]", "replace", empty, missing, initial}, observation{"[]", "replace", empty, empty, empty}},
		{populated, observation{`["new"]`, "replace", populated, populated, populated}, observation{`["new"]`, "replace", populated, populated, populated}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			old := record{[]string{"old"}}
			for _, path := range []struct {
				aware bool
				want  observation
			}{{false, tc.simple}, {true, tc.aware}} {
				got, err := observe(old, []byte(tc.input), path.aware)
				if err != nil || got != path.want {
					t.Fatalf("aware=%t got %+v err=%v want %+v", path.aware, got, err, path.want)
				}
				if !slices.Equal(old.Tags, []string{"old"}) {
					t.Fatal("changed old record")
				}
			}
		})
	}
}

func TestStoredStates(t *testing.T) {
	for _, start := range [][]string{nil, {}, {"old", "two"}} {
		for _, tc := range []struct {
			input string
			want  []string
		}{
			{missing, start}, {cleared, nil}, {empty, []string{}},
			{` {"tags":["ชา","","ชา","a\nb"]} `, []string{"ชา", "", "ชา", "a\nb"}},
		} {
			old := record{slices.Clone(start)}
			_, p, err := decodeBoth([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			got := p.apply(old)
			// DeepEqual distinguishes nil and []string{}.
			if !reflect.DeepEqual(got.Tags, tc.want) {
				t.Fatalf("start=%#v input=%s got=%#v", start, tc.input, got)
			}
			data, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var restored record
			if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(got, restored) {
				t.Fatal(string(data), err)
			}
			clear(got.Tags)
			if !reflect.DeepEqual(old.Tags, start) {
				t.Fatal("old record changed")
			}
		}
	}
}

func TestReuse(t *testing.T) {
	var p patch
	for _, input := range []string{populated, missing, empty, cleared, populated, empty, missing} {
		if err := json.Unmarshal([]byte(input), &p); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(p)
		if err != nil || string(data) != input {
			t.Fatalf("%s gave %s %v", input, data, err)
		}
	}
	// An absent field does not reset a reused plain destination.
	reused := plain{Tags: []string{"stale"}}
	if err := json.Unmarshal([]byte(missing), &reused); err != nil || !slices.Equal(reused.Tags, []string{"stale"}) {
		t.Fatal(reused, err)
	}
	fresh, _, err := decodeBoth([]byte(missing))
	if err != nil || fresh.Tags != nil {
		t.Fatal(fresh, err)
	}
}

func TestInvalidIsAtomic(t *testing.T) {
	for _, input := range []string{
		"", "null", "[]", "true", "42", `{"tags":`, `{"tags":[],}`, `{"tags":"bad"}`, `{"tags":{}}`,
		`{"tags":false}`, `{"tags":0}`, `{"tags":["ok",1]}`, `{"tags":[null]}`, `{"tags":[[]]}`,
		`{"other":[]}`, `{"Tags":[]}`, `{"tags":[],"other":true}`, `{"tags":null,"tags":[]}`,
		`{"tags":[],"t\u0061gs":null}`, populated + " {}", empty + " x", missing + " null",
	} {
		t.Run(input, func(t *testing.T) {
			p := patch{true, []string{"saved"}}
			if err := json.Unmarshal([]byte(input), &p); err == nil || !p.present || !slices.Equal(p.tags, []string{"saved"}) {
				t.Fatalf("partial decode %+v, err=%v", p, err)
			}
			old := record{[]string{"old"}}
			for _, aware := range []bool{false, true} {
				got, err := observe(old, []byte(input), aware)
				if err == nil || got != (observation{}) || !slices.Equal(old.Tags, []string{"old"}) {
					t.Fatalf("got %+v old=%v err=%v", got, old, err)
				}
			}
		})
	}
}

func TestOwnership(t *testing.T) {
	data := []byte(populated)
	simple, p, err := decodeBoth(data)
	if err != nil {
		t.Fatal(err)
	}
	clear(data)
	for _, change := range []patch{simple.intent(), p} {
		old := record{[]string{"old"}}
		first, second := change.apply(old), change.apply(old)
		first.Tags[0] = "edited"
		if change.tags[0] != "new" || second.Tags[0] != "new" || old.Tags[0] != "old" {
			t.Fatal("shared backing array")
		}
		change.tags[0] = "edited request"
		if second.Tags[0] != "new" {
			t.Fatal("stored data changed")
		}
	}
}

func TestConcurrentApply(t *testing.T) {
	old := record{[]string{"old"}}
	data := []byte(populated)
	simple, p, err := decodeBoth(data)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		for _, change := range []patch{{}, simple.intent(), p} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				want := "old"
				if change.present {
					want = "new"
				}
				for range 20 {
					got := change.apply(old)
					if len(got.Tags) != 1 || got.Tags[0] != want {
						t.Error("unexpected change")
						return
					}
					got.Tags[0] = "local"
				}
			}()
		}
	}
	wg.Wait()
}
