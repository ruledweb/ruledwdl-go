# Web Definition Language — Go Core Engine (`ruledwdl-go`)

> Pure Go implementation of the Web Definition Language (WDL) core component layout engine.

`ruledwdl-go` is a zero-dependency Go module replicating `@ruledwdl/csr` / `ruledwdl-php` / `ruledwdl-python` 1:1. It compiles WDL definitions (`REGISTRY`, `COMPONENTS`, `DATA`) directly to optimized HTML markup.

---

## Features

- **Zero External Dependencies**: Uses Go standard library (`fmt`, `strings`, `regexp`, `html`) with **0 third-party dependencies**.
- **WDL Layers Syntax v0.3.x**: Full Emmet-like layer expression parsing (`tag.semantic_id`, `>`, `+`, `<`, `<*N`, `<@N`, `*repeat`, `*loopKey`).
- **Registry Schema V2.1 Support**: Native Scoped CSS Rules (`@scope`), inheritance (`uses`), theme tokens, and `data-variant` emission.
- **High Concurrency & Thread Safety**: Pure, stateless execution loop safe for high-concurrency Goroutines and web servers.
- **Component Identifier Attributes**: Automatically emits `wdl-comp="{semantic_id}"` and `data-wdl-index` attributes.

---

## Installation

```bash
go get github.com/ruledweb/ruledwdl-go
```

---

## Usage Example

### Plain Go

```go
package main

import (
	"fmt"
	"github.com/ruledweb/ruledwdl-go"
)

func main() {
	registry := map[string]interface{}{
		"$version": "2.1",
		"card": map[string]interface{}{
			"class": "p-6 bg-slate-800 border border-slate-700 rounded-xl",
		},
	}

	components := []wdl.Component{
		{
			Layers: "div.card > h2.title + p.desc",
			Attr: map[string]interface{}{
				".title": map[string]interface{}{"text": "${title}", "class": "text-xl font-bold text-white"},
				".desc":  map[string]interface{}{"text": "${desc}", "class": "text-slate-400"},
			},
		},
	}

	data := map[string]interface{}{
		"title": "RuledWDL Go Engine",
		"desc":  "Fast, pure Go component layout rendering.",
	}

	htmlOutput, err := wdl.Render(registry, components, data, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(htmlOutput)
}
```

---

## Running Unit Tests & Examples

### Run Unit Tests
```bash
go test -v ./...
```

### Run Plain CLI Example
```bash
go run _examples/cli/main.go
```

### Run HTTP Web Server Example
```bash
go run _examples/web/main.go
```

---

## License

Licensed under [GNU Affero General Public License v3.0 (AGPL-3.0-or-later)](LICENSE).
