package format

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// yamlFormatter writes block-style YAML 1.2 via a JSON round-trip
// pre-pass. Sorted map keys, ambiguous strings JSON-quoted (RFC 8259
// ⊂ YAML 1.2 dq-scalar). The canonical parser dep is test-only.
type yamlFormatter struct{}

// Format marshals data to YAML and writes it to w.
func (yamlFormatter) Format(w io.Writer, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("yaml: marshal pre-pass: %w", err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("yaml: unmarshal pre-pass: %w", err)
	}
	return emitYAML(w, v, 0)
}

func emitYAML(w io.Writer, v any, indent int) error {
	pad := strings.Repeat("  ", indent)
	if isScalar(v) {
		_, err := fmt.Fprintln(w, yamlScalarInline(v))
		return err
	}
	switch x := v.(type) {
	case []any:
		if len(x) == 0 {
			_, err := fmt.Fprintln(w, "[]")
			return err
		}
		for _, item := range x {
			if isScalar(item) {
				if _, err := fmt.Fprintf(w, "%s- %s\n", pad, yamlScalarInline(item)); err != nil {
					return err
				}
				continue
			}
			if err := emitSeqItem(w, item, indent); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		return emitMap(w, x, indent, "")
	}
	return fmt.Errorf("yaml: unsupported type %T", v)
}

// emitMap: sorted keys; non-empty prefix joins first key on the dash line.
func emitMap(w io.Writer, m map[string]any, indent int, prefix string) error {
	pad := strings.Repeat("  ", indent)
	if len(m) == 0 {
		_, err := fmt.Fprintf(w, "%s%s{}\n", pad, prefix)
		return err
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	childIndent := indent
	if prefix != "" {
		childIndent = indent + 1
	}
	childPad := strings.Repeat("  ", childIndent)
	for i, k := range keys {
		val := m[k]
		keyStr := yamlKey(k)
		linePad := childPad
		linePrefix := ""
		if i == 0 && prefix != "" {
			linePad = pad
			linePrefix = prefix
		}
		if isScalar(val) {
			if _, err := fmt.Fprintf(w, "%s%s%s: %s\n", linePad, linePrefix, keyStr, yamlScalarInline(val)); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "%s%s%s:\n", linePad, linePrefix, keyStr); err != nil {
			return err
		}
		if err := emitYAML(w, val, childIndent+1); err != nil {
			return err
		}
	}
	return nil
}

// emitSeqItem: maps share the dash line; nested sequences dash-on-own-line.
func emitSeqItem(w io.Writer, item any, indent int) error {
	pad := strings.Repeat("  ", indent)
	if m, ok := item.(map[string]any); ok {
		return emitMap(w, m, indent, "- ")
	}
	if _, err := fmt.Fprintf(w, "%s-\n", pad); err != nil {
		return err
	}
	return emitYAML(w, item, indent+1)
}

func isScalar(v any) bool {
	switch v.(type) {
	case nil, bool, float64, string:
		return true
	case []any, map[string]any:
		return false
	}
	return false
}

func yamlScalarString(s string) string {
	if needsQuoting(s) {
		b, _ := json.Marshal(s)
		return string(b)
	}
	return s
}

func yamlScalarInline(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return fmt.Sprintf("%v", x)
	case float64:
		return yamlNumberString(x)
	case string:
		return yamlScalarString(x)
	}
	return fmt.Sprintf("%v", v)
}

// yamlNumberString: integer-valued floats emit as YAML ints (1 -> "1").
func yamlNumberString(x float64) string {
	if x == float64(int64(x)) {
		return fmt.Sprintf("%d", int64(x))
	}
	return fmt.Sprintf("%g", x)
}

func yamlKey(k string) string {
	if k == "" || needsQuoting(k) {
		b, _ := json.Marshal(k)
		return string(b)
	}
	return k
}

// needsQuoting: true if s would parse as a YAML keyword/number/reserved scalar.
// `:` and `#` are context-sensitive: `:` ambiguous only when followed by
// whitespace/EOL; `#` only when preceded by whitespace/SOL — so URLs stay plain.
func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off", "~":
		return true
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`',
			'\n', '\t', '\r':
			return true
		case ':':
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t' {
				return true
			}
		case '#':
			if i == 0 || s[i-1] == ' ' || s[i-1] == '\t' {
				return true
			}
		}
	}
	switch s[0] {
	case '-', '?', ',', '[', ']', '{', '}', ' ':
		return true
	}
	if s[len(s)-1] == ' ' || s[len(s)-1] == '\t' {
		return true
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}
