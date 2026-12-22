package handler

import (
	"net/http"
	"strconv"

	"besocrates-api/internal/model"
)

// quoteDTO определяет форму цитаты в API: { id, text, author, blurred }
type quoteDTO struct {
	ID      model.ID `json:"id"`
	Text    string   `json:"text"`
	Author  string   `json:"author"`
	Blurred bool     `json:"blurred"`
}

func toDTO(q model.Quote) quoteDTO {
	return quoteDTO{ID: q.ID, Text: q.Text, Author: q.Author, Blurred: q.Blurred}
}

type quoteInput struct {
	Text    string `json:"text"`
	Author  string `json:"author"`
	Blurred bool   `json:"blurred"`
}

type quoteHandlers struct{ svc QuoteService }

func (h *quoteHandlers) list(w http.ResponseWriter, r *http.Request) {
	qs, err := h.svc.List(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]quoteDTO, len(qs))
	for i, q := range qs {
		out[i] = toDTO(q)
	}
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, http.StatusOK, out)
}

func (h *quoteHandlers) create(w http.ResponseWriter, r *http.Request) {
	var in quoteInput
	if !readJSON(w, r, &in) {
		return
	}
	q, err := h.svc.Create(r.Context(), in.Text, in.Author, in.Blurred)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toDTO(q))
}

func (h *quoteHandlers) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in quoteInput
	if !readJSON(w, r, &in) {
		return
	}
	q, err := h.svc.Update(r.Context(), id, in.Text, in.Author, in.Blurred)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(q))
}

func (h *quoteHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func pathID(w http.ResponseWriter, r *http.Request) (model.ID, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeDomainError(w, model.ErrNotFound)
		return 0, false
	}
	return model.ID(id), true
}
