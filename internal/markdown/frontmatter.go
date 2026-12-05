package markdown

import "strings"

// parseFrontmatter splits a leading --- delimited header from the body.
// Values are deliberately plain strings: booleans are recognised only for
// Olistad, and indented "- " lines become a list under the previous key.
func parseFrontmatter(source []byte) (map[string]any, []byte) {
	text := strings.ReplaceAll(string(source), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return nil, source
	}

	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, source
	}

	meta := map[string]any{}
	lastKey := ""

	for _, line := range lines[1:end] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if isListLine(line) {
			appendValue(meta, lastKey, strings.TrimSpace(strings.TrimPrefix(trimmed, "-")))
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		lastKey = key

		if value == "" {
			meta[key] = nil
			continue
		}
		if key == "Olistad" && (value == "true" || value == "false") {
			meta[key] = value == "true"
			continue
		}
		meta[key] = value
	}

	return meta, []byte(strings.Join(lines[end+1:], "\n"))
}

func isListLine(line string) bool {
	return (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) &&
		strings.HasPrefix(strings.TrimSpace(line), "-")
}

func appendValue(meta map[string]any, key, value string) {
	if key == "" {
		return
	}

	values, ok := meta[key].([]any)
	if !ok {
		values = []any{}
	}

	meta[key] = append(values, value)
}
