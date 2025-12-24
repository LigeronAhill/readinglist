package home

import (
	"fmt"
	"net/http"
	"readinglist/internal/db"
)

type Handler struct {
	store *db.Client
	mux   *http.ServeMux
}

func New(store *db.Client, mux *http.ServeMux) {
	h := &Handler{
		store,
		mux,
	}
	mux.HandleFunc("GET /", h.home)
	mux.HandleFunc("GET /books", h.list)
	mux.HandleFunc("POST /books", h.add)
	mux.HandleFunc("GET /books/{id}", h.get)
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	comp := HomePage()
	comp.Render(r.Context(), w)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	books, err := h.store.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	comp := List(books)
	comp.Render(r.Context(), w)
}
func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	title := r.FormValue("title")
	author := r.FormValue("author")

	newBook, err := h.store.Create(r.Context(), title, author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%d", newBook.ID), http.StatusSeeOther)
}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	book, err := h.store.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	comp := Book(book)
	comp.Render(r.Context(), w)
}
