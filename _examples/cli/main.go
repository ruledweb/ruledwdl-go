package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ruledweb/ruledwdl-go"
)

func main() {
	fmt.Println("===========================================")
	fmt.Println("       WDL Go Layout Engine CLI Demo       ")
	fmt.Println("===========================================\n")

	registry := map[string]interface{}{
		"$version": "2.1",
		"hdr":      map[string]interface{}{"class": "border-b border-slate-800 py-4 mb-12"},
		"container": map[string]interface{}{"class": "container mx-auto px-4 flex justify-between items-center"},
		"logo":      map[string]interface{}{"class": "text-xl font-bold text-cyan-400"},
		"hero":      map[string]interface{}{"class": "text-center max-w-2xl mx-auto my-12"},
		"hero-title": map[string]interface{}{"class": "text-4xl font-extrabold tracking-tight mb-4 text-white"},
		"hero-desc":  map[string]interface{}{"class": "text-lg text-slate-400 mb-6"},
		"btn-primary": map[string]interface{}{"class": "px-6 py-3 bg-cyan-600 hover:bg-cyan-700 text-white font-medium rounded-lg shadow-lg transition-colors"},
		"card":        map[string]interface{}{"class": "p-6 bg-slate-800/50 border border-slate-700/50 rounded-xl mb-4"},
	}

	components := []wdl.Component{
		{
			Layers: "header.hdr > div.container > span.logo + nav.navigation",
			Attr: map[string]interface{}{
				".logo": map[string]interface{}{"text": "WDL Go Core Engine"},
			},
		},
		{
			Layers: "section.hero > h1.hero-title + p.hero-desc + a.btn-primary",
			Attr: map[string]interface{}{
				".hero-title":  map[string]interface{}{"text": "WDL Go Engine Core"},
				".hero-desc":   map[string]interface{}{"text": "A zero-dependency, pure Go port of Web Definition Language component rendering engine."},
				".btn-primary": map[string]interface{}{"text": "Get Started", "href": "#"},
			},
		},
		{
			Layers: "div.features > div.card*features > h3.title + p.desc",
			Attr: map[string]interface{}{
				".title": map[string]interface{}{"text": "${title}", "class": "text-xl font-bold text-cyan-300 mb-2"},
				".desc":  map[string]interface{}{"text": "${desc}", "class": "text-slate-400"},
			},
		},
	}

	data := map[string]interface{}{
		"features": []interface{}{
			map[string]interface{}{"title": "Zero External Dependencies", "desc": "Uses standard Go packages (fmt, strings, regexp, html)."},
			map[string]interface{}{"title": "Goroutine & HTTP Ready", "desc": "Pure stateless execution safe for high-concurrency HTTP servers."},
			map[string]interface{}{"title": "1:1 Spec Parity", "desc": "Identical rendering specification as @ruledwdl/csr, ruledwdl-php, and ruledwdl-python."},
		},
	}

	fmt.Println("Compiling WDL component definitions to HTML...")
	htmlOutput, err := wdl.Render(registry, components, data, nil)
	if err != nil {
		fmt.Printf("Error rendering HTML: %v\n", err)
		os.Exit(1)
	}

	outputPath := filepath.Join("_examples", "cli", "output.html")
	if err := os.WriteFile(outputPath, []byte(htmlOutput), 0644); err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Success! Compiled output size: %d bytes.\n", len(htmlOutput))
	fmt.Printf("Saved output to: %s\n\n", outputPath)
	fmt.Println("HTML Preview:")
	fmt.Println("--------------------------------------------------")
	if len(htmlOutput) > 300 {
		fmt.Println(htmlOutput[:300] + "...")
	} else {
		fmt.Println(htmlOutput)
	}
	fmt.Println("--------------------------------------------------")
}
