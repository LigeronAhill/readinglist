package books

import (
	"fmt"
	"net/http"
	"readinglist/internal/db"
)

type Handler struct {
	store *db.Client
}

func Serve(store *db.Client, mux *http.ServeMux) {
	h := &Handler{
		store,
	}
	mux.HandleFunc("GET /books", h.list)
	mux.HandleFunc("POST /books", h.add)
	mux.HandleFunc("POST /books/search", h.search)
	mux.HandleFunc("GET /books/{id}", h.get)
	mux.HandleFunc("PUT /books/{id}", h.update)
	mux.HandleFunc("DELETE /books/{id}", h.delete)
	mux.HandleFunc("GET /books/edit/{id}", h.bookform)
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
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.store.Delete(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte{})
}
func (h *Handler) bookform(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	book, err := h.store.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	comp := BookForm(book)
	comp.Render(r.Context(), w)
}
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	title := r.FormValue("title")
	author := r.FormValue("author")
	err = h.store.Update(r.Context(), id, title, author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%s", id), http.StatusSeeOther)
}
func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	q := r.FormValue("search")
	books, err := h.store.Search(r.Context(), q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	comp := List(books)
	comp.Render(r.Context(), w)
}
