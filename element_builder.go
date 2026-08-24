package wdl

import (
	"fmt"
	"html"
	"strings"
)

var voidTags = map[string]bool{
	"img": true, "br": true, "hr": true, "input": true, "link": true, "meta": true,
	"area": true, "base": true, "col": true, "embed": true, "param": true, "source": true,
	"track": true, "wbr": true,
}

var rawTextTags = map[string]bool{
	"script": true, "style": true,
}

var skipAttrs = map[string]bool{
	"alpine": true, "htmx": true, "attr-ref": true, "text": true, "class": true,
}

// Esc escapes string for HTML attributes and body text.
func Esc(val interface{}) string {
	if val == nil {
		return ""
	}
	return html.EscapeString(fmt.Sprintf("%v", val))
}

// BuildEl compiles AST Node into HTML element string.
func BuildEl(node *Node, attr, data, registry map[string]interface{}, opts map[string]interface{}) string {
	if opts == nil {
		opts = map[string]interface{}{}
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	if registry == nil {
		registry = map[string]interface{}{}
	}

	base := map[string]interface{}{}
	for _, c := range node.Classes {
		if entry, ok := registry[c]; ok {
			norm := NormalizeRegistryEntry(entry, nil)
			if res, ok := ResolveAll(norm, data).(map[string]interface{}); ok {
				for k, v := range res {
					base[k] = v
				}
			}
		}
	}

	matchedMap := MatchAttr(node, attr)
	matched := map[string]interface{}{}
	if res, ok := ResolveAll(matchedMap, data).(map[string]interface{}); ok {
		matched = res
	}

	res := map[string]interface{}{}
	for k, v := range base {
		res[k] = v
	}
	for k, v := range matched {
		res[k] = v
	}

	refKey := ""
	if r, ok := res["attr-ref"]; ok {
		refKey = ResolveStr(fmt.Sprintf("%v", r), data)
	}

	if refKey != "" {
		if refEntry, ok := registry[refKey]; ok {
			normRef := NormalizeRegistryEntry(refEntry, nil)
			if refResolved, ok := ResolveAll(normRef, data).(map[string]interface{}); ok {
				res = map[string]interface{}{}
				for k, v := range refResolved {
					res[k] = v
				}
				for k, v := range matched {
					res[k] = v
				}
			}
		}
	}

	flat := map[string]interface{}{}
	for k, v := range res {
		flat[k] = v
	}
	if alpineObj, ok := res["alpine"].(map[string]interface{}); ok {
		for k, v := range alpineObj {
			flat[k] = v
		}
	}
	if htmxObj, ok := res["htmx"].(map[string]interface{}); ok {
		for k, v := range htmxObj {
			flat[k] = v
		}
	}

	if _, ok := flat["wdl-comp"]; !ok || flat["wdl-comp"] == "" {
		if len(node.Classes) > 0 {
			flat["wdl-comp"] = node.Classes[0]
		} else {
			flat["wdl-comp"] = node.Tag
		}
	}

	if idxVal, ok := data["_index"]; ok && idxVal != nil {
		if _, ok := flat["data-wdl-index"]; !ok {
			flat["data-wdl-index"] = fmt.Sprintf("%v", idxVal)
		}
	}

	allCls := []string{}
	if baseClass, ok := base["class"].(string); ok && baseClass != "" {
		allCls = append(allCls, strings.Fields(baseClass)...)
	}
	if flatClass, ok := flat["class"].(string); ok && flatClass != "" {
		allCls = append(allCls, strings.Fields(flatClass)...)
	}
	allCls = append(allCls, node.Classes...)

	// Unique class list preserving order
	uniqCls := []string{}
	seen := map[string]bool{}
	for _, c := range allCls {
		if c != "" && !seen[c] {
			seen[c] = true
			uniqCls = append(uniqCls, c)
		}
	}

	attrsStr := ""
	if len(uniqCls) > 0 {
		attrsStr += fmt.Sprintf(` class="%s"`, strings.Join(uniqCls, " "))
	}
	if node.ID != "" {
		attrsStr += fmt.Sprintf(` id="%s"`, node.ID)
	}

	for k, v := range flat {
		if skipAttrs[k] || v == nil || fmt.Sprintf("%v", v) == "" {
			continue
		}
		attrsStr += fmt.Sprintf(` %s="%s"`, k, Esc(v))
	}

	tag := node.Tag
	if tag == "" {
		tag = "div"
	}
	if voidTags[tag] {
		return fmt.Sprintf("<%s%s>", tag, attrsStr)
	}

	txt := ""
	if resText, ok := res["text"]; ok && resText != nil && fmt.Sprintf("%v", resText) != "" {
		strText := fmt.Sprintf("%v", resText)
		if rawTextTags[tag] {
			txt = strText
		} else if transformFn, ok := opts["transformText"].(func(string, *Node) string); ok {
			txt = transformFn(strText, node)
		} else {
			txt = Esc(strText)
		}
	}

	childrenHTML := ""
	for _, child := range node.Children {
		childrenHTML += ToHTML(child, attr, data, registry, opts)
	}

	body := childrenHTML
	if body == "" {
		body = txt
	}

	return fmt.Sprintf("<%s%s>%s</%s>", tag, attrsStr, body, tag)
}

// ToHTML compiles node into HTML, handling array loop repeats (*items).
func ToHTML(node *Node, attr, data, registry map[string]interface{}, opts map[string]interface{}) string {
	if opts == nil {
		opts = map[string]interface{}{}
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	if registry == nil {
		registry = map[string]interface{}{}
	}

	if node.LoopKey != "" {
		itemsVal := ResolvePath(data, node.LoopKey)
		if itemsSlice, ok := itemsVal.([]interface{}); ok && len(itemsSlice) > 0 {
			renderedItems := make([]string, len(itemsSlice))
			for idx, item := range itemsSlice {
				itemMap := map[string]interface{}{}
				if m, ok := item.(map[string]interface{}); ok {
					for k, v := range m {
						itemMap[k] = v
					}
				} else {
					itemMap["value"] = item
				}

				subData := map[string]interface{}{}
				for k, v := range data {
					subData[k] = v
				}
				for k, v := range itemMap {
					subData[k] = v
				}
				subData["_index"] = idx

				nodeCopy := *node
				nodeCopy.LoopKey = ""
				renderedItems[idx] = BuildEl(&nodeCopy, attr, subData, registry, opts)
			}
			return strings.Join(renderedItems, "")
		}
		return ""
	}

	return BuildEl(node, attr, data, registry, opts)
}
