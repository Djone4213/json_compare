package compare

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
)

// Diff describes a single difference between two JSON values.
type Diff struct {
	Path   string
	Left   string
	Right  string
	Reason string
}

// Options configures JSON comparison behavior.
type Options struct {
	// IgnoreKeyOrder ignores object key order when comparing objects.
	IgnoreKeyOrder bool
	// IgnoreArrayOrder compares arrays as multisets (presence and count, not position).
	IgnoreArrayOrder bool
}

// CompareFiles reads and compares two JSON files.
func CompareFiles(pathLeft, pathRight string, opts Options) ([]Diff, error) {
	left, err := parseFile(pathLeft)
	if err != nil {
		return nil, fmt.Errorf("left file: %w", err)
	}

	right, err := parseFile(pathRight)
	if err != nil {
		return nil, fmt.Errorf("right file: %w", err)
	}

	return CompareValues(left, right, opts), nil
}

func parseFile(path string) (any, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, err
	}

	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}

	return normalize(v), nil
}

func normalize(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			out[k] = normalize(child)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, child := range val {
			out[i] = normalize(child)
		}
		return out
	default:
		return val
	}
}

// CompareValues compares two decoded JSON values and returns all differences.
func CompareValues(left, right any, opts Options) []Diff {
	var diffs []Diff
	compareAt("$", left, right, opts, &diffs)
	return diffs
}

func compareAt(path string, left, right any, opts Options, diffs *[]Diff) {
	leftType := jsonType(left)
	rightType := jsonType(right)

	if leftType != rightType {
		*diffs = append(*diffs, Diff{
			Path:   path,
			Left:   formatValue(left),
			Right:  formatValue(right),
			Reason: fmt.Sprintf("тип отличается: %s vs %s", leftType, rightType),
		})
		return
	}

	switch leftType {
	case "null":
		return
	case "boolean", "string":
		if !reflect.DeepEqual(left, right) {
			*diffs = append(*diffs, Diff{
				Path:   path,
				Left:   formatValue(left),
				Right:  formatValue(right),
				Reason: "значение отличается",
			})
		}
	case "number":
		if !numbersEqual(left, right) {
			*diffs = append(*diffs, Diff{
				Path:   path,
				Left:   formatValue(left),
				Right:  formatValue(right),
				Reason: "число отличается",
			})
		}
	case "array":
		leftArr := left.([]any)
		rightArr := right.([]any)
		if opts.IgnoreArrayOrder {
			compareArraysUnordered(path, leftArr, rightArr, opts, diffs)
		} else {
			compareArraysOrdered(path, leftArr, rightArr, opts, diffs)
		}
	case "object":
		leftObj := left.(map[string]any)
		rightObj := right.(map[string]any)

		if !opts.IgnoreKeyOrder {
			leftKeys := objectKeys(leftObj)
			rightKeys := objectKeys(rightObj)
			if !reflect.DeepEqual(leftKeys, rightKeys) {
				*diffs = append(*diffs, Diff{
					Path:   path,
					Left:   formatKeyOrder(leftKeys),
					Right:  formatKeyOrder(rightKeys),
					Reason: "порядок ключей отличается",
				})
			}
		}

		leftKeys := sortedKeys(leftObj)
		rightKeys := sortedKeys(rightObj)

		allKeys := mergeKeys(leftKeys, rightKeys)
		for _, key := range allKeys {
			childPath := fmt.Sprintf("%s.%s", path, key)
			leftVal, leftOk := leftObj[key]
			rightVal, rightOk := rightObj[key]

			switch {
			case leftOk && !rightOk:
				*diffs = append(*diffs, Diff{
					Path:   childPath,
					Left:   formatValue(leftVal),
					Right:  "<отсутствует>",
					Reason: "ключ есть только слева",
				})
			case !leftOk && rightOk:
				*diffs = append(*diffs, Diff{
					Path:   childPath,
					Left:   "<отсутствует>",
					Right:  formatValue(rightVal),
					Reason: "ключ есть только справа",
				})
			default:
				compareAt(childPath, leftVal, rightVal, opts, diffs)
			}
		}
	}
}

func compareArraysOrdered(path string, leftArr, rightArr []any, opts Options, diffs *[]Diff) {
	if len(leftArr) != len(rightArr) {
		*diffs = append(*diffs, Diff{
			Path:   path,
			Left:   fmt.Sprintf("количество=%d", len(leftArr)),
			Right:  fmt.Sprintf("количество=%d", len(rightArr)),
			Reason: "количество элементов массива отличается",
		})
	}

	maxLen := len(leftArr)
	if len(rightArr) > maxLen {
		maxLen = len(rightArr)
	}
	for i := 0; i < maxLen; i++ {
		childPath := fmt.Sprintf("%s[%d]", path, i)
		if i >= len(leftArr) {
			*diffs = append(*diffs, Diff{
				Path:   childPath,
				Left:   "<отсутствует>",
				Right:  formatValue(rightArr[i]),
				Reason: "элемент есть только справа",
			})
			continue
		}
		if i >= len(rightArr) {
			*diffs = append(*diffs, Diff{
				Path:   childPath,
				Left:   formatValue(leftArr[i]),
				Right:  "<отсутствует>",
				Reason: "элемент есть только слева",
			})
			continue
		}
		compareAt(childPath, leftArr[i], rightArr[i], opts, diffs)
	}
}

func compareArraysUnordered(path string, leftArr, rightArr []any, opts Options, diffs *[]Diff) {
	if len(leftArr) != len(rightArr) {
		*diffs = append(*diffs, Diff{
			Path:   path,
			Left:   fmt.Sprintf("количество=%d", len(leftArr)),
			Right:  fmt.Sprintf("количество=%d", len(rightArr)),
			Reason: "количество элементов массива отличается",
		})
	}

	used := make([]bool, len(rightArr))
	for _, leftItem := range leftArr {
		found := false
		for j, rightItem := range rightArr {
			if used[j] {
				continue
			}
			if valuesEqual(leftItem, rightItem, opts) {
				used[j] = true
				found = true
				break
			}
		}
		if !found {
			*diffs = append(*diffs, Diff{
				Path:   path,
				Left:   formatValue(leftItem),
				Right:  "<отсутствует>",
				Reason: "элемент есть только слева",
			})
		}
	}

	for j, rightItem := range rightArr {
		if used[j] {
			continue
		}
		*diffs = append(*diffs, Diff{
			Path:   path,
			Left:   "<отсутствует>",
			Right:  formatValue(rightItem),
			Reason: "элемент есть только справа",
		})
	}
}

func valuesEqual(left, right any, opts Options) bool {
	return len(CompareValues(left, right, opts)) == 0
}

func jsonType(v any) string {
	if v == nil {
		return "null"
	}

	switch v.(type) {
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return "unknown"
	}
}

func numbersEqual(a, b any) bool {
	af, aok := toFloat64(a)
	bf, bok := toFloat64(b)
	if !aok || !bok {
		return reflect.DeepEqual(a, b)
	}
	return af == bf
}

func toFloat64(v any) (float64, bool) {
	n, ok := v.(float64)
	return n, ok
}

func objectKeys(obj map[string]any) []string {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	return keys
}

func sortedKeys(obj map[string]any) []string {
	keys := objectKeys(obj)
	sort.Strings(keys)
	return keys
}

func mergeKeys(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))

	for _, k := range a {
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			out = append(out, k)
		}
	}
	for _, k := range b {
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			out = append(out, k)
		}
	}

	sort.Strings(out)
	return out
}

func formatKeyOrder(keys []string) string {
	data, err := json.Marshal(keys)
	if err != nil {
		return fmt.Sprintf("%v", keys)
	}
	return string(data)
}

func formatValue(v any) string {
	if v == nil {
		return "null"
	}

	switch val := v.(type) {
	case string:
		data, err := json.Marshal(val)
		if err != nil {
			return strconv.Quote(val)
		}
		return string(data)
	default:
		data, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", val)
		}
		return string(data)
	}
}
