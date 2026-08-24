package wdl

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	localCssVarRegex  = regexp.MustCompile(`\$_{([a-zA-Z0-9_-]+)}`)
	globalCssVarRegex = regexp.MustCompile(`\$\{([a-zA-Z0-9_-]+)\}`)
)

// NormalizeRegistryResult contains normalized output from registry compilation.
type NormalizeRegistryResult struct {
	NormalizedRegistry map[string]interface{} `json:"normalizedRegistry"`
	ThemeCss           string                 `json:"themeCss"`
	ComponentCss       string                 `json:"componentCss"`
}

// ExpandCssValue expands CSS property values with local and global token references.
func ExpandCssValue(val interface{}, localVars, globalTokens map[string]interface{}) string {
	if val == nil {
		return ""
	}
	result := fmt.Sprintf("%v", val)

	result = localCssVarRegex.ReplaceAllStringFunc(result, func(m string) string {
		loc := localCssVarRegex.FindStringSubmatch(m)
		if len(loc) > 1 {
			res, ok := ResolveVariableValue(loc[1], localVars, globalTokens)
			if ok {
				return res
			}
		}
		return m
	})

	result = globalCssVarRegex.ReplaceAllStringFunc(result, func(m string) string {
		loc := globalCssVarRegex.FindStringSubmatch(m)
		if len(loc) > 1 {
			return fmt.Sprintf("var(--%s)", loc[1])
		}
		return m
	})

	return result
}

// CompileComponentRules compiles Schema V2.1 Scoped CSS rules into native @scope blocks.
func CompileComponentRules(key string, entry map[string]interface{}, globalTokens map[string]interface{}, tag string) string {
	if entry == nil {
		return ""
	}
	if tag == "" {
		tag = "div"
	}

	localVars := map[string]interface{}{}
	if v, ok := entry["vars"].(map[string]interface{}); ok {
		localVars = v
	}

	rootBody := []string{}
	nestedBody := []string{}

	// 1. Process flat rules array
	if rules, ok := entry["rules"].([]interface{}); ok {
		for _, r := range rules {
			if ruleMap, ok := r.(map[string]interface{}); ok {
				if cssMap, ok := ruleMap["css"].(map[string]interface{}); ok {
					decls := ""
					for p, v := range cssMap {
						decls += fmt.Sprintf("%s:%s;", p, ExpandCssValue(v, localVars, globalTokens))
					}
					sel := ":scope"
					if s, ok := ruleMap["selector"].(string); ok && s != "" {
						sel = s
					}
					media := ""
					if m, ok := ruleMap["media"].(string); ok {
						media = m
					}

					if sel == ":scope" && media == "" {
						rootBody = append(rootBody, decls)
					} else if media != "" {
						nestedBody = append(nestedBody, fmt.Sprintf("@media %s{%s{%s}}", media, sel, decls))
					} else {
						nestedBody = append(nestedBody, fmt.Sprintf("%s{%s}", sel, decls))
					}
				}
			}
		}
	}

	// 2. Process variant CSS rule maps
	if variants, ok := entry["variants"].(map[string]interface{}); ok {
		for vName, vDef := range variants {
			if vDefMap, ok := vDef.(map[string]interface{}); ok {
				if cssMap, ok := vDefMap["css"].(map[string]interface{}); ok {
					decls := ""
					for p, v := range cssMap {
						decls += fmt.Sprintf("%s:%s;", p, ExpandCssValue(v, localVars, globalTokens))
					}
					nestedBody = append(nestedBody, fmt.Sprintf(`:scope[data-variant="%s"]{%s}`, vName, decls))
				}
			}
		}
	}

	if len(rootBody) == 0 && len(nestedBody) == 0 {
		return ""
	}

	bodyStr := strings.Join(rootBody, "") + strings.Join(nestedBody, "")
	return fmt.Sprintf("@scope (%s.%s){:scope{%s}}", tag, key, bodyStr)
}

// CompileGlobalTokens compiles __tokens__.vars into a :root CSS block.
func CompileGlobalTokens(tokensVars map[string]interface{}) string {
	if tokensVars == nil || len(tokensVars) == 0 {
		return ""
	}
	rules := []string{}
	for k, v := range tokensVars {
		if v != nil && fmt.Sprintf("%v", v) != "" {
			rules = append(rules, fmt.Sprintf("  --%s: %v;", k, v))
		}
	}
	if len(rules) == 0 {
		return ""
	}
	return ":root {\n" + strings.Join(rules, "\n") + "\n}"
}

// ResolveTokenInheritance resolves token inheritance (uses) recursively.
func ResolveTokenInheritance(key string, registry map[string]interface{}, visited map[string]bool) map[string]interface{} {
	if visited == nil {
		visited = map[string]bool{}
	}

	raw, ok := registry[key].(map[string]interface{})
	if !ok || raw == nil {
		return map[string]interface{}{}
	}
	if visited[key] {
		res := map[string]interface{}{}
		for k, v := range raw {
			res[k] = v
		}
		return res
	}
	visited[key] = true

	uses, ok := raw["uses"].([]interface{})
	if !ok || len(uses) == 0 {
		res := map[string]interface{}{}
		for k, v := range raw {
			res[k] = v
		}
		return res
	}

	merged := map[string]interface{}{
		"vars":        map[string]interface{}{},
		"base":        "",
		"variants":    map[string]interface{}{},
		"states":      map[string]interface{}{},
		"breakpoints": map[string]interface{}{},
		"containers":  map[string]interface{}{},
		"scopes":      map[string]interface{}{},
		"rules":       []interface{}{},
	}

	for _, parentKeyItem := range uses {
		parentKey := fmt.Sprintf("%v", parentKeyItem)
		parentResolved := ResolveTokenInheritance(parentKey, registry, visited)
		if len(parentResolved) > 0 {
			if parentVars, ok := parentResolved["vars"].(map[string]interface{}); ok {
				for k, v := range parentVars {
					merged["vars"].(map[string]interface{})[k] = v
				}
			}
			if parentBase, ok := parentResolved["base"].(string); ok && parentBase != "" {
				currBase := merged["base"].(string)
				if currBase != "" {
					merged["base"] = currBase + " " + parentBase
				} else {
					merged["base"] = parentBase
				}
			}
			for _, field := range []string{"variants", "states", "breakpoints", "containers", "scopes"} {
				if parentObj, ok := parentResolved[field].(map[string]interface{}); ok {
					for k, v := range parentObj {
						merged[field].(map[string]interface{})[k] = v
					}
				}
			}
			if parentRules, ok := parentResolved["rules"].([]interface{}); ok {
				merged["rules"] = append(merged["rules"].([]interface{}), parentRules...)
			}
		}
	}

	res := map[string]interface{}{}
	for k, v := range merged {
		res[k] = v
	}
	for k, v := range raw {
		res[k] = v
	}

	// Merge vars
	mergedVars := map[string]interface{}{}
	if mv, ok := merged["vars"].(map[string]interface{}); ok {
		for k, v := range mv {
			mergedVars[k] = v
		}
	}
	if rv, ok := raw["vars"].(map[string]interface{}); ok {
		for k, v := range rv {
			mergedVars[k] = v
		}
	}
	res["vars"] = mergedVars

	// Merge base
	mergedBase := merged["base"].(string)
	rawBase := ""
	if b, ok := raw["base"].(string); ok {
		rawBase = b
	}
	baseParts := []string{}
	if mergedBase != "" {
		baseParts = append(baseParts, mergedBase)
	}
	if rawBase != "" {
		baseParts = append(baseParts, rawBase)
	}
	res["base"] = strings.Join(baseParts, " ")

	// Merge map fields
	for _, field := range []string{"variants", "states", "breakpoints", "containers", "scopes"} {
		mObj := map[string]interface{}{}
		if mo, ok := merged[field].(map[string]interface{}); ok {
			for k, v := range mo {
				mObj[k] = v
			}
		}
		if ro, ok := raw[field].(map[string]interface{}); ok {
			for k, v := range ro {
				mObj[k] = v
			}
		}
		res[field] = mObj
	}

	// Merge rules
	mergedRules := []interface{}{}
	if mr, ok := merged["rules"].([]interface{}); ok {
		mergedRules = append(mergedRules, mr...)
	}
	if rr, ok := raw["rules"].([]interface{}); ok {
		mergedRules = append(mergedRules, rr...)
	}
	res["rules"] = mergedRules

	return res
}

// NormalizeRegistryEntry normalizes single registry entry into flat element attribute map.
func NormalizeRegistryEntry(entry interface{}, globalTokens map[string]interface{}) map[string]interface{} {
	if entry == nil {
		return map[string]interface{}{}
	}

	if strEntry, ok := entry.(string); ok {
		return map[string]interface{}{"class": strEntry}
	}

	entryMap, ok := entry.(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}

	v2Keys := map[string]bool{
		"base": true, "variants": true, "states": true, "breakpoints": true,
		"containers": true, "scopes": true, "uses": true, "vars": true, "rules": true,
	}
	isV2 := false
	for k := range entryMap {
		if v2Keys[k] {
			isV2 = true; break
		}
	}

	if !isV2 {
		res := map[string]interface{}{}
		for k, v := range entryMap {
			res[k] = v
		}
		return res
	}

	localVars := map[string]interface{}{}
	if v, ok := entryMap["vars"].(map[string]interface{}); ok {
		localVars = v
	}

	classes := []string{}

	if baseStr, ok := entryMap["base"].(string); ok && baseStr != "" {
		classes = append(classes, ExpandScopedVars(baseStr, localVars, globalTokens))
	}

	activeVariant := ""
	if dv, ok := entryMap["defaultVariant"].(string); ok {
		activeVariant = dv
	}
	if variants, ok := entryMap["variants"].(map[string]interface{}); ok && len(variants) > 0 {
		if activeVariant == "" {
			for k := range variants {
				activeVariant = k
				break
			}
		}
		if activeVariant != "" && variants[activeVariant] != nil {
			if vVal, ok := variants[activeVariant].(string); ok {
				classes = append(classes, ExpandScopedVars(vVal, localVars, globalTokens))
			}
		}
	}

	for _, fieldName := range []string{"states", "breakpoints", "containers"} {
		if obj, ok := entryMap[fieldName].(map[string]interface{}); ok {
			for stateKey, cls := range obj {
				if clsStr, ok := cls.(string); ok && clsStr != "" {
					expanded := ExpandScopedVars(clsStr, localVars, globalTokens)
					parts := strings.Fields(expanded)
					formattedParts := make([]string, len(parts))
					for i, c := range parts {
						if strings.Contains(c, ":") {
							formattedParts[i] = c
						} else {
							formattedParts[i] = fmt.Sprintf("%s:%s", stateKey, c)
						}
					}
					classes = append(classes, strings.Join(formattedParts, " "))
				}
			}
		}
	}

	finalClass := strings.TrimSpace(strings.Join(classes, " "))
	extraAttrs := map[string]interface{}{}

	for k, v := range entryMap {
		if !v2Keys[k] && k != "defaultVariant" {
			extraAttrs[k] = v
		}
	}

	if activeVariant != "" {
		if _, ok := extraAttrs["data-variant"]; !ok {
			extraAttrs["data-variant"] = activeVariant
		}
	}

	res := map[string]interface{}{"class": finalClass}
	for k, v := range extraAttrs {
		res[k] = v
	}
	return res
}

// NormalizeRegistry normalizes full raw REGISTRY map.
func NormalizeRegistry(rawRegistry map[string]interface{}) NormalizeRegistryResult {
	if rawRegistry == nil {
		return NormalizeRegistryResult{
			NormalizedRegistry: map[string]interface{}{},
			ThemeCss:           "",
			ComponentCss:       "",
		}
	}

	globalTokens := map[string]interface{}{}
	if tokensObj, ok := rawRegistry["__tokens__"].(map[string]interface{}); ok {
		if varsObj, ok := tokensObj["vars"].(map[string]interface{}); ok {
			globalTokens = varsObj
		}
	}
	themeCss := CompileGlobalTokens(globalTokens)

	normalizedRegistry := map[string]interface{}{}
	componentCssRules := []string{}

	for key := range rawRegistry {
		if key == "__tokens__" || key == "$version" {
			continue
		}
		resolvedEntry := ResolveTokenInheritance(key, rawRegistry, nil)
		normalizedRegistry[key] = NormalizeRegistryEntry(resolvedEntry, globalTokens)

		compCss := CompileComponentRules(key, resolvedEntry, globalTokens, "div")
		if compCss != "" {
			componentCssRules = append(componentCssRules, compCss)
		}
	}

	return NormalizeRegistryResult{
		NormalizedRegistry: normalizedRegistry,
		ThemeCss:           themeCss,
		ComponentCss:       strings.Join(componentCssRules, "\n"),
	}
}
