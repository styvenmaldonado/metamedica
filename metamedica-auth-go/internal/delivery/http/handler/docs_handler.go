package handler

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gorilla/mux"
)

type DocsHandler struct {
	templates map[string]*template.Template
}

func NewDocsHandler() *DocsHandler {
	templates := make(map[string]*template.Template)
	// We assume this runs from the root of the project
	templates["docs"] = template.Must(template.ParseFiles("web/templates/docs.html"))

	return &DocsHandler{
		templates: templates,
	}
}

func (h *DocsHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/docs", h.ServeDocs).Methods(http.MethodGet)
	r.HandleFunc("/openapi.yaml", h.ServeSpec).Methods(http.MethodGet)
}

func (h *DocsHandler) ServeDocs(w http.ResponseWriter, r *http.Request) {
	tmpl := h.templates["docs"]
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, "Failed to render docs", http.StatusInternalServerError)
	}
}

func (h *DocsHandler) ServeSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	http.ServeFile(w, r, filepath.Join("api", "openapi.yaml"))
}
