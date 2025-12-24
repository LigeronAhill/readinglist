package home

import (
	"net/http"
)

func Serve(mux *http.ServeMux) {
	mux.HandleFunc("GET /", home)
}

func home(w http.ResponseWriter, r *http.Request) {
	comp := HomePage()
	comp.Render(r.Context(), w)
}
