package wdl

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var allowedOps = map[string]bool{
	"":  true,
	">": true,
	"+": true,
	"<": true,
}

var (
	repeaterOpRegex = regexp.MustCompile(`^<\*\d+$`)
	depthOpRegex    = regexp.MustCompile(`^<@\d+$`)
)

// LayerTuple represents a 5-element tuple: [depth, operator, tag, semantic_id, repeator]
type LayerTuple struct {
	Depth      int
	Operator   string
	Tag        string
	SemanticID string
	Repeator   string
}

// ValidateOperator validates a WDL operator string.
func ValidateOperator(op string) (string, error) {
	if op == "" {
		return "", nil
	}
	strOp := strings.TrimSpace(op)
	if allowedOps[strOp] {
		return strOp, nil
	}
	if repeaterOpRegex.MatchString(strOp) || depthOpRegex.MatchString(strOp) {
		return strOp, nil
	}
	return "", fmt.Errorf(`WDLDomTree: Invalid operator "%s". Allowed operators are: "", ">", "+", "<", "<*N", "<@N"`, op)
}

// ValidateSemanticID strictly enforces 1 semantic_id per node (no .class1.class2).
func ValidateSemanticID(sem string) (string, error) {
	if sem == "" {
		return "", nil
	}
	strSem := strings.TrimPrefix(strings.TrimSpace(sem), ".")
	if strings.Contains(strSem, ".") {
		return "", fmt.Errorf(`WDLDomTree: Multiple dot selectors in "%s" are not allowed. WDL Layers strictly enforce one semantic_id per node (no .class1.class2)`, sem)
	}
	return strSem, nil
}

// ParseStringTokenToTuple parses a single WDL token string into a LayerTuple.
func ParseStringTokenToTuple(tokenStr string) (LayerTuple, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return LayerTuple{Depth: 0, Operator: "", Tag: "div", SemanticID: "", Repeator: ""}, nil
	}

	str := strings.TrimSpace(tokenStr)
	op := ""

	if strings.HasPrefix(str, "<*") {
		loc := regexp.MustCompile(`^<\*\d+`).FindStringIndex(str)
		if loc != nil {
			op = str[loc[0]:loc[1]]
			str = strings.TrimSpace(str[len(op):])
		}
	} else if strings.HasPrefix(str, "<@") {
		loc := regexp.MustCompile(`^<@\d+`).FindStringIndex(str)
		if loc != nil {
			op = str[loc[0]:loc[1]]
			str = strings.TrimSpace(str[len(op):])
		}
	} else if strings.HasPrefix(str, ">") {
		op = ">"
		str = strings.TrimSpace(str[1:])
	} else if strings.HasPrefix(str, "+") {
		op = "+"
		str = strings.TrimSpace(str[1:])
	} else if strings.HasPrefix(str, "<") {
		count := 0
		for strings.HasPrefix(str, "<") {
			count++
			str = str[1:]
		}
		if count > 1 {
			op = fmt.Sprintf("<*%d", count)
		} else {
			op = "<"
		}
		str = strings.TrimSpace(str)
	}

	validOp, err := ValidateOperator(op)
	if err != nil {
		return LayerTuple{}, err
	}

	repeator := ""
	multIdx := strings.Index(str, "*")
	if multIdx != -1 {
		repeator = str[multIdx+1:]
		str = str[:multIdx]
	}

	tag := "div"
	sem := ""

	if strings.Contains(str, ".") {
		parts := strings.Split(str, ".")
		if len(parts) > 2 {
			return LayerTuple{}, fmt.Errorf(`WDLDomTree: Multiple dot selectors in "%s" are not allowed. WDL Layers strictly enforce one semantic_id per node (no .class1.class2)`, tokenStr)
		}
		if parts[0] != "" {
			tag = parts[0]
		}
		validSem, err := ValidateSemanticID(parts[1])
		if err != nil {
			return LayerTuple{}, err
		}
		sem = validSem
	} else {
		if str != "" {
			tag = str
		}
	}

	return LayerTuple{
		Depth:      0,
		Operator:   validOp,
		Tag:        strings.ToLower(tag),
		SemanticID: sem,
		Repeator:   repeator,
	}, nil
}

// NormalizeTuple converts interface input into a validated LayerTuple.
func NormalizeTuple(entry interface{}) (LayerTuple, error) {
	switch v := entry.(type) {
	case LayerTuple:
		return v, nil
	case string:
		return ParseStringTokenToTuple(v)
	case map[string]interface{}:
		depth := 0
		if d, ok := v["depth"].(int); ok {
			depth = d
		} else if dStr, ok := v["depth"].(string); ok {
			if parsed, err := strconv.Atoi(dStr); err == nil {
				depth = parsed
			}
		}
		op := ""
		if o, ok := v["op"].(string); ok {
			op = o
		} else if o, ok := v["operator"].(string); ok {
			op = o
		}
		validOp, err := ValidateOperator(op)
		if err != nil {
			return LayerTuple{}, err
		}
		tag := "div"
		if t, ok := v["tag"].(string); ok {
			tag = t
		} else if t, ok := v["node"].(string); ok {
			tag = t
		}
		sem := ""
		if s, ok := v["semantic_id"].(string); ok {
			sem = s
		} else if s, ok := v["class"].(string); ok {
			sem = s
		}
		validSem, err := ValidateSemanticID(sem)
		if err != nil {
			return LayerTuple{}, err
		}
		rep := ""
		if r, ok := v["repeator"].(string); ok {
			rep = r
		} else if r, ok := v["loopKey"].(string); ok {
			rep = r
		}
		return LayerTuple{Depth: depth, Operator: validOp, Tag: strings.ToLower(tag), SemanticID: validSem, Repeator: rep}, nil
	}
	return LayerTuple{Depth: 0, Operator: "", Tag: "div", SemanticID: "", Repeator: ""}, nil
}

// WDLDomTree manages WDL layer states.
type WDLDomTree struct {
	State []LayerTuple
}

// NewWDLDomTree creates a new empty or initialized WDLDomTree.
func NewWDLDomTree(input interface{}) (*WDLDomTree, error) {
	tree := &WDLDomTree{State: []LayerTuple{}}
	if input != nil {
		if err := tree.Load(input); err != nil {
			return nil, err
		}
	}
	return tree, nil
}

// Load loads tokens, strings, or slices into WDLDomTree.
func (t *WDLDomTree) Load(input interface{}) error {
	if input == nil {
		t.State = []LayerTuple{}
		return nil
	}

	switch v := input.(type) {
	case *WDLDomTree:
		t.State = append([]LayerTuple{}, v.State...)
		return nil
	case string:
		tokens := strings.Fields(strings.TrimSpace(v))
		tuples := make([]LayerTuple, len(tokens))
		for i, tok := range tokens {
			tuple, err := ParseStringTokenToTuple(tok)
			if err != nil {
				return err
			}
			tuples[i] = tuple
		}
		t.State = tuples
		return nil
	case []string:
		tuples := make([]LayerTuple, len(v))
		for i, tok := range v {
			tuple, err := ParseStringTokenToTuple(tok)
			if err != nil {
				return err
			}
			tuples[i] = tuple
		}
		t.State = tuples
		return nil
	case []interface{}:
		tuples := make([]LayerTuple, len(v))
		for i, item := range v {
			tuple, err := NormalizeTuple(item)
			if err != nil {
				return err
			}
			tuples[i] = tuple
		}
		t.State = tuples
		return nil
	}
	return nil
}

// Length returns number of tuples.
func (t *WDLDomTree) Length() int {
	return len(t.State)
}

// GetAt returns tuple at index.
func (t *WDLDomTree) GetAt(index int) *LayerTuple {
	if index < 0 || index >= len(t.State) {
		return nil
	}
	item := t.State[index]
	return &item
}

// FindIndexByClass returns index matching semantic_id.
func (t *WDLDomTree) FindIndexByClass(semanticID string) int {
	validSem, err := ValidateSemanticID(semanticID)
	if err != nil {
		return -1
	}
	for i, tuple := range t.State {
		if tuple.SemanticID == validSem {
			return i
		}
	}
	return -1
}

// FindIndexByTag returns index matching tag.
func (t *WDLDomTree) FindIndexByTag(tag string) int {
	target := strings.ToLower(tag)
	for i, tuple := range t.State {
		if tuple.Tag == target {
			return i
		}
	}
	return -1
}

// Append adds a new tuple.
func (t *WDLDomTree) Append(depth int, operator, tag, semanticID, repeator string) error {
	validOp, err := ValidateOperator(operator)
	if err != nil {
		return err
	}
	validSem, err := ValidateSemanticID(semanticID)
	if err != nil {
		return err
	}
	if tag == "" {
		tag = "div"
	}
	if depth < 0 {
		depth = 0
	}
	t.State = append(t.State, LayerTuple{
		Depth:      depth,
		Operator:   validOp,
		Tag:        strings.ToLower(tag),
		SemanticID: validSem,
		Repeator:   repeator,
	})
	return nil
}

// Wrap wraps targetIndex inside wrapperTag.wrapperSemanticID.
func (t *WDLDomTree) Wrap(targetIndex int, wrapperTag, wrapperSemanticID string) error {
	if targetIndex < 0 || targetIndex >= len(t.State) {
		return nil
	}
	target := t.State[targetIndex]
	parentDepth := target.Depth

	validSem, err := ValidateSemanticID(wrapperSemanticID)
	if err != nil {
		return err
	}
	if wrapperTag == "" {
		wrapperTag = "div"
	}

	op := target.Operator
	if op == "" {
		op = "+"
	}

	wrapper := LayerTuple{
		Depth:      parentDepth,
		Operator:   op,
		Tag:        strings.ToLower(wrapperTag),
		SemanticID: validSem,
		Repeator:   "",
	}

	t.State = append(t.State[:targetIndex], append([]LayerTuple{wrapper}, t.State[targetIndex:]...)...)

	// Indent target node as child of wrapper
	t.State[targetIndex+1].Depth = parentDepth + 1
	t.State[targetIndex+1].Operator = ">"
	return nil
}

// ToTuples returns a copy of tuples slice.
func (t *WDLDomTree) ToTuples() []LayerTuple {
	tuples := make([]LayerTuple, len(t.State))
	copy(tuples, t.State)
	return tuples
}

// ToString converts state to WDL layers string expression.
func (t *WDLDomTree) ToString() string {
	tokens := make([]string, len(t.State))
	for i, tuple := range t.State {
		op := ""
		if tuple.Operator != "" {
			op = tuple.Operator + " "
		}
		tag := tuple.Tag
		if tag == "" {
			tag = "div"
		}
		sem := ""
		if tuple.SemanticID != "" {
			sem = "." + tuple.SemanticID
		}
		rep := ""
		if tuple.Repeator != "" {
			if strings.HasPrefix(tuple.Repeator, "*") {
				rep = tuple.Repeator
			} else {
				rep = "*" + tuple.Repeator
			}
		}
		tokens[i] = fmt.Sprintf("%s%s%s%s", op, tag, sem, rep)
	}
	return strings.Join(tokens, " ")
}
