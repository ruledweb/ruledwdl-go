package wdl

// Component represents a WDL component definition entry.
type Component struct {
	Layers  string                 `json:"layers"`
	Attr    map[string]interface{} `json:"attr"`
	RawHTML string                 `json:"_raw_html,omitempty"`
}

// Render compiles WDL component definitions (REGISTRY, COMPONENTS, DATA) into clean HTML markup.
func Render(registry map[string]interface{}, components []Component, data map[string]interface{}, opts map[string]interface{}) (string, error) {
	if registry == nil {
		registry = map[string]interface{}{}
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	if opts == nil {
		opts = map[string]interface{}{}
	}

	if transformDataFn, ok := opts["transformData"].(func(map[string]interface{}) map[string]interface{}); ok {
		data = transformDataFn(data)
	}

	normRes := NormalizeRegistry(registry)
	normalizedRegistry := normRes.NormalizedRegistry

	output := ""
	for _, comp := range components {
		if comp.RawHTML != "" {
			output += comp.RawHTML
			continue
		}

		layersExpr := comp.Layers
		if layersExpr == "" {
			layersExpr = "div"
		}

		attrMap := comp.Attr
		if attrMap == nil {
			attrMap = map[string]interface{}{}
		}

		nodes, err := ParseLayers(layersExpr)
		if err != nil {
			return "", err
		}

		for _, node := range nodes {
			output += ToHTML(node, attrMap, data, normalizedRegistry, opts)
		}
	}

	return output, nil
}

// RenderRaw compiles untyped component maps.
func RenderRaw(registry map[string]interface{}, components []map[string]interface{}, data map[string]interface{}, opts map[string]interface{}) (string, error) {
	comps := make([]Component, len(components))
	for i, c := range components {
		layers := "div"
		if l, ok := c["layers"].(string); ok {
			layers = l
		}
		var attr map[string]interface{}
		if a, ok := c["attr"].(map[string]interface{}); ok {
			attr = a
		}
		rawHTML := ""
		if rh, ok := c["_raw_html"].(string); ok {
			rawHTML = rh
		}
		comps[i] = Component{Layers: layers, Attr: attr, RawHTML: rawHTML}
	}
	return Render(registry, comps, data, opts)
}
