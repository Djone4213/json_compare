package compare

import (
	"fmt"
	"strings"
)

// FormatReport renders comparison result as text.
func FormatReport(leftPath, rightPath string, diffs []Diff, err error) string {
	var b strings.Builder

	if err != nil {
		fmt.Fprintf(&b, "ошибка сравнения\n")
		fmt.Fprintf(&b, "слева:  %s\n", leftPath)
		fmt.Fprintf(&b, "справа: %s\n\n", rightPath)
		fmt.Fprintf(&b, "%v\n", err)
		return b.String()
	}

	fmt.Fprintf(&b, "слева:  %s\n", leftPath)
	fmt.Fprintf(&b, "справа: %s\n\n", rightPath)

	if len(diffs) == 0 {
		b.WriteString("JSON файлы идентичны\n")
		return b.String()
	}

	fmt.Fprintf(&b, "Найдено отличий: %d\n\n", len(diffs))
	for i, d := range diffs {
		fmt.Fprintf(&b, "%d. %s\n", i+1, d.Path)
		fmt.Fprintf(&b, "   причина: %s\n", d.Reason)
		fmt.Fprintf(&b, "   слева:   %s\n", d.Left)
		fmt.Fprintf(&b, "   справа:  %s\n\n", d.Right)
	}

	return b.String()
}
