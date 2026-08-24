package wdl

import (
	"fmt"
	"regexp"
	"strings"
)

var scopedVarRegex = regexp.MustCompile(`([a-zA-Z0-9_@:-]+-)?\$_{([a-zA-Z0-9_-]+)}`)

// ResolveVariableValue resolves a local or global token variable name into a CSS expression or raw value.
func ResolveVariableValue(varName string, localVars, globalVars map[string]interface{}) (string, bool) {
	if localVars == nil {
		localVars = map[string]interface{}{}
	}
	if globalVars == nil {
		globalVars = map[string]interface{}{}
	}

	val, exists := localVars[varName]
	if !exists {
		val, exists = globalVars[varName]
		if exists && val != nil {
			return fmt.Sprintf("var(--%s)", varName), true
		}
		return "", false
	}

	valStr := fmt.Sprintf("%v", val)
	if strings.HasPrefix(valStr, "${") && strings.HasSuffix(valStr, "}") {
		userTokenKey := strings.TrimSpace(valStr[2 : len(valStr)-1])
		return fmt.Sprintf("var(--%s)", userTokenKey), true
	}

	return valStr, true
}

// ExpandScopedVars expands prefix-$_{scoped-var} placeholder syntax into Tailwind arbitrary utility classes.
func ExpandScopedVars(classString string, localVars, globalVars map[string]interface{}) string {
	if classString == "" || !strings.Contains(classString, "$_{") {
		return classString
	}

	return scopedVarRegex.ReplaceAllStringFunc(classString, func(m string) string {
		matches := scopedVarRegex.FindStringSubmatch(m)
		if len(matches) < 3 {
			return m
		}
		prefix := matches[1]
		varName := matches[2]

		resolved, ok := ResolveVariableValue(varName, localVars, globalVars)
		if !ok {
			return m
		}

		if prefix != "" {
			return fmt.Sprintf("%s[%s]", prefix, resolved)
		}
		return resolved
	})
}
