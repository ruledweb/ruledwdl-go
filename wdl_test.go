package wdl

import (
	"strings"
	"testing"
)

func TestLayersParserDeindentation(t *testing.T) {
	// 1) < operator de-indents
	ast, err := ParseLayers("header>div.container>h1+p<div.banner")
	if err != nil {
		t.Fatalf("ParseLayers error: %v", err)
	}
	header := ast[0]
	container := header.Children[0]
	banner := header.Children[1]

	if header.Tag != "header" {
		t.Errorf("expected header, got %s", header.Tag)
	}
	if len(container.Classes) == 0 || container.Classes[0] != "container" {
		t.Errorf("expected class container, got %v", container.Classes)
	}
	if len(container.Children) != 2 {
		t.Errorf("expected 2 children in container, got %d", len(container.Children))
	}
	if len(banner.Classes) == 0 || banner.Classes[0] != "banner" {
		t.Errorf("expected class banner, got %v", banner.Classes)
	}

	// 2) << operator de-indents multiple levels
	astMulti, err := ParseLayers("div.shell>main>article>h1<<footer")
	if err != nil {
		t.Fatalf("ParseLayers error: %v", err)
	}
	shell := astMulti[0]
	footer := shell.Children[1]
	if len(shell.Children) != 2 {
		t.Errorf("expected 2 children in shell, got %d", len(shell.Children))
	}
	if shell.Children[0].Tag != "main" {
		t.Errorf("expected main tag, got %s", shell.Children[0].Tag)
	}
	if footer.Tag != "footer" {
		t.Errorf("expected footer tag, got %s", footer.Tag)
	}
}

func TestAdvancedOperators(t *testing.T) {
	// <*3 operator de-indents 3 levels
	astRep, err := ParseLayers("div.shell>main>article>h1<*3footer")
	if err != nil {
		t.Fatalf("ParseLayers error: %v", err)
	}
	if len(astRep) != 2 {
		t.Fatalf("expected 2 root nodes, got %d", len(astRep))
	}
	if astRep[0].Tag != "div" || astRep[1].Tag != "footer" {
		t.Errorf("expected div and footer root nodes, got %s and %s", astRep[0].Tag, astRep[1].Tag)
	}

	// <@1 operator de-indents directly to depth 1 (child of shell)
	astDepth, err := ParseLayers("div.shell>main>article>h1<@1footer")
	if err != nil {
		t.Fatalf("ParseLayers error: %v", err)
	}
	shellDepth := astDepth[0]
	footerDepth := shellDepth.Children[1]
	if len(shellDepth.Children) != 2 {
		t.Errorf("expected 2 children in shell, got %d", len(shellDepth.Children))
	}
	if footerDepth.Tag != "footer" {
		t.Errorf("expected footer tag, got %s", footerDepth.Tag)
	}
}

func TestSingleSemanticIDEnforcement(t *testing.T) {
	_, err := ParseLayers("div.card.featured")
	if err == nil {
		t.Fatalf("expected error for multiple dot selectors, got nil")
	}
	if !strings.Contains(err.Error(), "Multiple dot selectors in") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestWDLDomTree(t *testing.T) {
	tree, err := NewWDLDomTree([]string{
		"form.login",
		"> div.container",
		"> h2.title",
		"+ input.email",
		"<@1 a.forgot",
	})
	if err != nil {
		t.Fatalf("WDLDomTree error: %v", err)
	}
	if tree.Length() != 5 {
		t.Errorf("expected length 5, got %d", tree.Length())
	}
	expectedStr := "form.login > div.container > h2.title + input.email <@1 a.forgot"
	if tree.ToString() != expectedStr {
		t.Errorf("expected string %s, got %s", expectedStr, tree.ToString())
	}
	if tree.FindIndexByClass("title") != 2 {
		t.Errorf("expected index 2 for title, got %d", tree.FindIndexByClass("title"))
	}
}

func TestDataResolver(t *testing.T) {
	data := map[string]interface{}{"name": "World", "user": map[string]interface{}{"role": "Admin"}}
	res := ResolveStr("Hello ${name}", data)
	if res != "Hello World" {
		t.Errorf("expected Hello World, got %s", res)
	}
	pathRes := ResolvePath(data, "user.role")
	if pathRes != "Admin" {
		t.Errorf("expected Admin, got %v", pathRes)
	}
}

func TestTokenExpander(t *testing.T) {
	expanded := ExpandScopedVars("p-$_{pad} bg-$_{bg}", map[string]interface{}{
		"pad": "${spacing-card}",
		"bg":  "#ffffff",
	}, nil)
	expected := "p-[var(--spacing-card)] bg-[#ffffff]"
	if expanded != expected {
		t.Errorf("expected %s, got %s", expected, expanded)
	}
}

func TestRegistryCompiler(t *testing.T) {
	rawRegistry := map[string]interface{}{
		"__tokens__": map[string]interface{}{
			"vars": map[string]interface{}{
				"bg":           "#ffffff",
				"spacing-card": "1.5rem",
			},
		},
		"btn": map[string]interface{}{
			"base": "py-2 px-4 rounded-$_{radius}",
			"vars": map[string]interface{}{"radius": "0.375rem"},
		},
		"btn-primary": map[string]interface{}{
			"uses": []interface{}{"btn"},
			"base": "bg-blue-500 text-white hover:bg-blue-600",
		},
	}
	norm := NormalizeRegistry(rawRegistry)
	themeCss := norm.ThemeCss
	btnPrimary := norm.NormalizedRegistry["btn-primary"].(map[string]interface{})

	if !strings.Contains(themeCss, "--bg: #ffffff;") {
		t.Errorf("expected theme CSS to contain --bg: #ffffff;, got %s", themeCss)
	}
	classStr := btnPrimary["class"].(string)
	if !strings.Contains(classStr, "py-2 px-4 rounded-[0.375rem]") || !strings.Contains(classStr, "bg-blue-500") {
		t.Errorf("expected btn-primary class to inherit py-2 px-4 rounded-[0.375rem] and bg-blue-500, got %s", classStr)
	}
}

func TestFullRenderWithLoopsAndHooks(t *testing.T) {
	registry := map[string]interface{}{
		"$version": "2.1",
		"card": map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{
					"selector": ":scope",
					"css":      map[string]interface{}{"display": "flex", "padding": "16px"},
				},
			},
		},
	}
	components := []Component{
		{
			Layers: "div.card > h1.title + div.list > p.item*items",
			Attr: map[string]interface{}{
				".title": map[string]interface{}{"text": "Header"},
				".item":  map[string]interface{}{"text": "${val}"},
			},
		},
	}
	data := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"val": "one"},
			map[string]interface{}{"val": "two"},
		},
	}

	opts := map[string]interface{}{
		"transformText": func(txt string, node *Node) string {
			for _, c := range node.Classes {
				if c == "title" {
					return strings.ToUpper(txt)
				}
			}
			return txt
		},
	}

	htmlOutput, err := Render(registry, components, data, opts)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}

	if !strings.Contains(htmlOutput, `<h1 class="title" wdl-comp="title">HEADER</h1>`) {
		t.Errorf("expected uppercase HEADER in title, got: %s", htmlOutput)
	}
	if !strings.Contains(htmlOutput, `data-wdl-index="0"`) || !strings.Contains(htmlOutput, `data-wdl-index="1"`) {
		t.Errorf("expected data-wdl-index 0 and 1, got: %s", htmlOutput)
	}
	if !strings.Contains(htmlOutput, "one") || !strings.Contains(htmlOutput, "two") {
		t.Errorf("expected items one and two, got: %s", htmlOutput)
	}
}
