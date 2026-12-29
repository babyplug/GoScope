package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Stored data always includes tags. A nil list and an empty list are distinct.
type record struct {
	Tags []string `json:"tags"`
}

type plain struct {
	Tags []string `json:"tags,omitempty"`
}

// The plain path has to choose a meaning for nil. Here it means keep.
func (p plain) intent() patch {
	return patch{present: p.Tags != nil, tags: p.Tags}
}

type patch struct {
	present bool
	tags    []string
}

// UnmarshalJSON accepts a single optional "tags" key. json.Unmarshal checks
// the entire document, including any trailing data, before calling this method.
func (p *patch) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	start, err := d.Token()
	if err != nil {
		return err
	}
	if start != json.Delim('{') {
		return errors.New("expected a patch object")
	}
	var next patch
	if d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		if key != "tags" {
			return fmt.Errorf("unexpected patch key %q", key)
		}
		next.present = true
		// A null element silently becomes "" in []string. Check it explicitly.
		var values []*string
		if err := d.Decode(&values); err != nil {
			return fmt.Errorf("tags: %w", err)
		}
		if values != nil {
			next.tags = make([]string, len(values))
			for i, v := range values {
				if v == nil {
					return fmt.Errorf("tags[%d] cannot be null", i)
				}
				next.tags[i] = *v
			}
		}
		if d.More() {
			return errors.New("duplicate or extra patch key")
		}
	}
	end, err := d.Token()
	if err != nil {
		return err
	}
	if end != json.Delim('}') {
		return errors.New("expected end of patch object")
	}
	// Replace the receiver only after validation, including when tags is absent.
	*p = next
	return nil
}

func (p patch) MarshalJSON() ([]byte, error) {
	if !p.present {
		return []byte("{}"), nil
	}
	return json.Marshal(record{Tags: p.tags})
}

func (p patch) action() string {
	switch {
	case !p.present:
		return "keep"
	case p.tags == nil:
		return "clear"
	default:
		return "replace"
	}
}

func (p patch) apply(old record) record {
	tags := old.Tags
	if p.present {
		tags = p.tags
	}
	// Clone preserves nil vs non-nil empty and detaches the result on keep too.
	return record{Tags: slices.Clone(tags)}
}

// Validate once for both paths. The plain decoder uses only the original
// bytes and a fresh zero value, never the presence bit from the strict path.
func decodeBoth(data []byte) (plain, patch, error) {
	var aware patch
	if err := json.Unmarshal(data, &aware); err != nil {
		return plain{}, patch{}, err
	}
	var simple plain
	if err := json.Unmarshal(data, &simple); err != nil {
		return plain{}, patch{}, err
	}
	return simple, aware, nil
}
