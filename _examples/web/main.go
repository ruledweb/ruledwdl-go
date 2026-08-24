package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ruledweb/ruledwdl-go"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		registry := map[string]interface{}{
			"$version": "2.1",
			"card":      map[string]interface{}{"class": "p-6 bg-slate-900 border border-slate-800 rounded-xl shadow-md mb-4"},
		}

		components := []wdl.Component{
			{
				Layers: "header.hdr > h1.title + p.subtitle < div.grid > div.card*metrics > h3.label + div.val",
				Attr: map[string]interface{}{
					".title":    map[string]interface{}{"text": "Go net/http + RuledWDL Server", "class": "text-2xl font-bold text-white"},
					".subtitle": map[string]interface{}{"text": "High-performance native Go HTML component rendering", "class": "text-slate-400 mb-6"},
					".label":    map[string]interface{}{"text": "${label}", "class": "text-sm text-slate-400 font-medium mb-1"},
					".val":      map[string]interface{}{"text": "${value}", "class": "text-3xl font-extrabold text-cyan-400"},
				},
			},
		}

		data := map[string]interface{}{
			"metrics": []interface{}{
				map[string]interface{}{"label": "Goroutines Active", "value": "1,048"},
				map[string]interface{}{"label": "Requests / sec", "value": "45,800"},
				map[string]interface{}{"label": "Render Latency", "value": "0.15 ms"},
			},
		}

		bodyHTML, err := wdl.Render(registry, components, data, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fullPage := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>RuledWDL Go Web Server</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-slate-950 text-slate-100 min-h-screen p-8">
  <div class="max-w-4xl mx-auto">
    %s
  </div>
</body>
</html>`, bodyHTML)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(fullPage))
	})

	port := ":8020"
	log.Printf("Starting WDL Go HTTP server on http://localhost%s ...\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
