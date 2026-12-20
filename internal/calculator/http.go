package calculator

import (
	"html/template"
	"log"
	"net/http"
	"strings"

	"nplot/web"
)

var page = template.Must(template.ParseFS(web.Files, "index.html"))

// Handler serves the calculator page, HTMX plot updates and embedded assets.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", calculator)
	mux.HandleFunc("POST /{$}", calculator)
	mux.Handle("GET /static/", http.FileServerFS(web.Files))
	return mux
}

func calculator(w http.ResponseWriter, r *http.Request) {
	cells := []cell{{Binding: "f(x) = sin(x)"}, {Binding: "g(x) = x^2 / 4 - 2"}}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid or oversized form", http.StatusBadRequest)
			return
		}
		if r.PostForm.Has("binding") {
			bindings, declarations := r.PostForm["binding"], r.PostForm["declaration"]
			hidden := r.PostForm["hidden"]
			showArea, areaAt := r.PostForm["showArea"], r.PostForm["areaAt"]
			if len(bindings) != len(declarations) || (hidden != nil && len(bindings) != len(hidden)) ||
				(showArea != nil && len(bindings) != len(showArea)) || (areaAt != nil && len(bindings) != len(areaAt)) {
				http.Error(w, "Invalid cell list", http.StatusBadRequest)
				return
			}
			cells = make([]cell, len(bindings))
			for i, binding := range bindings {
				if strings.ContainsAny(declarations[i]+binding, "\r\n") {
					http.Error(w, "Each cell must contain one expression", http.StatusBadRequest)
					return
				}
				cells[i] = cell{Declaration: declarations[i], Binding: binding, Hidden: hidden != nil && hidden[i] == "true"}
				cells[i].ShowArea = showArea != nil && showArea[i] == "true"
				if areaAt != nil {
					cells[i].AreaAt = areaAt[i]
				}
			}
		} else {
			cells = legacyCells(r.PostForm.Get("expressions"))
		}
	}
	v := plotCells(cells, readViewport(r))
	v.Cells = cells
	v.CellLimit = maxCurves
	for len(v.Cells) < 2 {
		v.Cells = append(v.Cells, cell{})
	}
	tmpl := "index.html"
	if r.Header.Get("HX-Request") == "true" {
		tmpl = "plot"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.ExecuteTemplate(w, tmpl, v); err != nil {
		log.Print(err)
	}
}
