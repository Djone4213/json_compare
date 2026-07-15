package compare

import (
	"testing"
)

func TestCompareValues_nestedStructures_orderedArray(t *testing.T) {
	left := map[string]any{
		"name": "Alice",
		"tags": []any{"go", "json"},
		"meta": map[string]any{
			"version": float64(1),
			"items": []any{
				map[string]any{"id": float64(1), "active": true},
				map[string]any{"id": float64(2), "active": false},
			},
		},
	}

	right := map[string]any{
		"name": "Alice",
		"tags": []any{"go", "json"},
		"meta": map[string]any{
			"version": float64(1),
			"items": []any{
				map[string]any{"id": float64(1), "active": true},
				map[string]any{"id": float64(2), "active": true},
			},
		},
	}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: false,
	})
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d: %+v", len(diffs), diffs)
	}

	if diffs[0].Path != "$.meta.items[1].active" {
		t.Fatalf("unexpected path: %s", diffs[0].Path)
	}
}

func TestCompareValues_nestedStructures_unorderedArray(t *testing.T) {
	left := map[string]any{
		"items": []any{
			map[string]any{"id": float64(1), "active": true},
			map[string]any{"id": float64(2), "active": false},
		},
	}

	right := map[string]any{
		"items": []any{
			map[string]any{"id": float64(2), "active": true},
			map[string]any{"id": float64(1), "active": true},
		},
	}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if len(diffs) != 2 {
		t.Fatalf("expected 2 diffs, got %d: %+v", len(diffs), diffs)
	}
}

func TestCompareValues_keyOrder(t *testing.T) {
	left := map[string]any{"a": float64(1), "b": float64(2)}
	right := map[string]any{"b": float64(2), "a": float64(1)}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   false,
		IgnoreArrayOrder: true,
	})
	if len(diffs) != 1 {
		t.Fatalf("expected key order diff, got %d", len(diffs))
	}
	if diffs[0].Reason != "порядок ключей отличается" {
		t.Fatalf("unexpected reason: %s", diffs[0].Reason)
	}

	diffs = CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if len(diffs) != 0 {
		t.Fatalf("expected no diffs when ignoring key order, got %d", len(diffs))
	}
}

func TestCompareValues_arrayOrderIgnored(t *testing.T) {
	left := map[string]any{"items": []any{float64(1), float64(2), float64(3)}}
	right := map[string]any{"items": []any{float64(3), float64(1), float64(2)}}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if len(diffs) != 0 {
		t.Fatalf("expected no diffs for reordered array, got %d: %+v", len(diffs), diffs)
	}
}

func TestCompareValues_arrayDuplicates(t *testing.T) {
	left := map[string]any{"items": []any{float64(1), float64(2), float64(2)}}
	right := map[string]any{"items": []any{float64(2), float64(1), float64(2)}}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if len(diffs) != 0 {
		t.Fatalf("expected no diffs for multiset match, got %d: %+v", len(diffs), diffs)
	}
}

func TestCompareValues_arrayLength(t *testing.T) {
	left := map[string]any{"items": []any{float64(1), float64(2)}}
	right := map[string]any{"items": []any{float64(1)}}

	diffs := CompareValues(left, right, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if len(diffs) < 2 {
		t.Fatalf("expected count and missing element diffs, got %d", len(diffs))
	}
}
