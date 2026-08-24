package wdl

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var pathExprRegex = regexp.MustCompile(`\$\{([\w.]+)\}`)

// ResolvePath resolves path (e.g., "user.name" or "items.0.title") against data map.
func ResolvePath(data interface{}, path string) interface{} {
	if path == "" || data == nil {
		return ""
	}
	keys := strings.Split(path, ".")
	var curr interface{} = data

	for _, k := range keys {
		if curr == nil {
			return ""
		}
		switch v := curr.(type) {
		case map[string]interface{}:
			if val, ok := v[k]; ok {
				curr = val
			} else {
				return ""
			}
		case []interface{}:
			if idx, err := strconv.Atoi(k); err == nil {
				if idx >= 0 && idx < len(v) {
					curr = v[idx]
				} else {
					return ""
				}
			} else {
				return ""
			}
		default:
			return ""
		}
	}

	if curr == nil {
		return ""
	}
	return curr
}

// ResolveStr replaces ${path.to.var} placeholders in a string.
func ResolveStr(strVal string, data map[string]interface{}) string {
	if strVal == "" || !strings.Contains(strVal, "${") {
		return strVal
	}
	return pathExprRegex.ReplaceAllStringFunc(strVal, func(m string) string {
		loc := pathExprRegex.FindStringSubmatch(m)
		if len(loc) > 1 {
			res := ResolvePath(data, loc[1])
			if res == nil {
				return ""
			}
			return fmt.Sprintf("%v", res)
		}
		return m
	})
}

// ResolveAll recursively resolves variables across maps, slices, and strings.
func ResolveAll(obj interface{}, data map[string]interface{}) interface{} {
	if obj == nil {
		return nil
	}
	switch v := obj.(type) {
	case string:
		return ResolveStr(v, data)
	case []interface{}:
		res := make([]interface{}, len(v))
		for i, item := range v {
			res[i] = ResolveAll(item, data)
		}
		return res
	case map[string]interface{}:
		res := make(map[string]interface{}, len(v))
		for k, val := range v {
			res[k] = ResolveAll(val, data)
		}
		return res
	}
	return obj
}
