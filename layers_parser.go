package wdl

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Node represents an AST layer node.
type Node struct {
	Tag      string                 `json:"tag"`
	Classes  []string               `json:"classes"`
	Children []*Node                `json:"children"`
	ID       string                 `json:"id,omitempty"`
	LoopKey  string                 `json:"loopKey,omitempty"`
	Repeat   int                    `json:"repeat,omitempty"`
	Extra    map[string]interface{} `json:"-"`
}

var badCharRegex = regexp.MustCompile(`[{}\[\]^]`)

// ParseLayers parses a raw layers string or WDLDomTree into an AST []*Node.
func ParseLayers(raw interface{}) ([]*Node, error) {
	switch v := raw.(type) {
	case *WDLDomTree:
		return ParseLayers(v.ToString())
	case []string:
		tree, err := NewWDLDomTree(v)
		if err != nil {
			return nil, err
		}
		return ParseLayers(tree.ToString())
	case []interface{}:
		tree, err := NewWDLDomTree(v)
		if err != nil {
			return nil, err
		}
		return ParseLayers(tree.ToString())
	}

	str := fmt.Sprintf("%v", raw)
	str = strings.ReplaceAll(str, "(", "")
	str = strings.ReplaceAll(str, ")", "")

	if loc := badCharRegex.FindString(str); loc != "" {
		hint := ""
		switch loc {
		case "{", "}":
			hint = "Inline text `{...}` is not supported. Reference DATA with ${key} or set text via attr object."
		case "[", "]":
			hint = "Inline attributes `[name=value]` are not supported. Put attributes in attr object."
		case "^":
			hint = "Climb-up `^` is not supported. Use `<` for de-indentation / subset instead."
		}
		return nil, fmt.Errorf(`parseLayers: unsupported character "%s" in "%s". %s`, loc, str, hint)
	}

	root := &Node{Tag: "__root__", Classes: []string{}, Children: []*Node{}}
	stack := []*Node{root}
	top := func() *Node { return stack[len(stack)-1] }

	i := 0
	length := len(str)

	parseElementToken := func() (*Node, error) {
		isComponent := false
		if i < length && str[i] == '@' {
			isComponent = true
			i++
		}

		tag := ""
		for i < length && (unicode.IsLetter(rune(str[i])) || unicode.IsDigit(rune(str[i])) || str[i] == '_' || str[i] == '-') {
			tag += string(str[i])
			i++
		}

		elemID := ""
		if loc := regexp.MustCompile(`#([\w-]+)`).FindStringSubmatch(tag); len(loc) > 1 {
			elemID = loc[1]
		}

		classes := []string{}
		for i < length && str[i] == '.' {
			if len(classes) >= 1 {
				errToken := ""
				if isComponent {
					errToken = "@"
				}
				errToken += tag + "." + classes[0] + "."
				i++
				for i < length && (unicode.IsLetter(rune(str[i])) || unicode.IsDigit(rune(str[i])) || str[i] == '_' || str[i] == '-') {
					errToken += string(str[i])
					i++
				}
				return nil, fmt.Errorf(`parseLayers: Multiple dot selectors in "%s" are not allowed. WDL Layers strictly enforce one semantic_id per element (e.g. "tag.semantic_id"). For additional CSS classes, use REGISTRY tokens or the attr object (e.g. attr['.%s'].class)`, errToken, classes[0])
			}
			i++
			cls := ""
			for i < length && (unicode.IsLetter(rune(str[i])) || unicode.IsDigit(rune(str[i])) || str[i] == '_' || str[i] == '-') {
				cls += string(str[i])
				i++
			}
			if cls != "" {
				classes = append(classes, cls)
			}
		}

		repeat := 1
		loopKey := ""
		if i < length && str[i] == '*' {
			i++
			mult := ""
			for i < length && (unicode.IsLetter(rune(str[i])) || unicode.IsDigit(rune(str[i])) || str[i] == '_' || str[i] == '.') {
				mult += string(str[i])
				i++
			}
			if parsed, err := strconv.Atoi(mult); err == nil {
				repeat = parsed
			} else if mult != "" {
				loopKey = mult
			}
		}

		nodeTag := tag
		if nodeTag == "" {
			nodeTag = "div"
		}
		if isComponent {
			nodeTag = "@" + nodeTag
		}

		node := &Node{
			Tag:      nodeTag,
			Classes:  classes,
			Children: []*Node{},
			ID:       elemID,
			LoopKey:  loopKey,
			Repeat:   repeat,
		}

		return node, nil
	}

	for i < length {
		ch := str[i]
		if ch == '>' {
			parent := top()
			if len(parent.Children) > 0 {
				last := parent.Children[len(parent.Children)-1]
				stack = append(stack, last)
			}
			i++
		} else if ch == '+' {
			i++
		} else if ch == '<' {
			i++
			if i < length && str[i] == '*' {
				i++
				numStr := ""
				for i < length && unicode.IsDigit(rune(str[i])) {
					numStr += string(str[i])
					i++
				}
				count := 1
				if numStr != "" {
					if parsed, err := strconv.Atoi(numStr); err == nil {
						count = parsed
					}
				}
				for k := 0; k < count; k++ {
					if len(stack) > 1 {
						stack = stack[:len(stack)-1]
					}
				}
			} else if i < length && str[i] == '@' {
				i++
				numStr := ""
				for i < length && unicode.IsDigit(rune(str[i])) {
					numStr += string(str[i])
					i++
				}
				targetDepth := 0
				if numStr != "" {
					if parsed, err := strconv.Atoi(numStr); err == nil {
						targetDepth = parsed
					}
				}
				targetStackLen := targetDepth + 1
				for len(stack) > targetStackLen && len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
			} else {
				count := 1
				for i < length && str[i] == '<' {
					count++
					i++
				}
				for k := 0; k < count; k++ {
					if len(stack) > 1 {
						stack = stack[:len(stack)-1]
					}
				}
			}
		} else if unicode.IsSpace(rune(ch)) {
			i++
		} else {
			el, err := parseElementToken()
			if err != nil {
				return nil, err
			}
			top().Children = append(top().Children, el)
		}
	}

	return root.Children, nil
}

// MatchAttr matches a node's semantic_id or tag against an attr map.
func MatchAttr(node *Node, attr map[string]interface{}) map[string]interface{} {
	if attr == nil {
		return map[string]interface{}{}
	}
	for _, c := range node.Classes {
		dotKey := "." + c
		if val, ok := attr[dotKey].(map[string]interface{}); ok {
			return val
		}
	}
	if val, ok := attr[node.Tag].(map[string]interface{}); ok {
		return val
	}
	return map[string]interface{}{}
}
