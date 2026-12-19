package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"besocrates-api/internal/model"
)

const maxBody = 64 << 10

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "Слишком большой запрос")
		} else {
			writeError(w, http.StatusBadRequest, "Не удалось прочитать запрос")
		}
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError определяет формат ошибок для фронта: { "error": "текст" }
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeDomainError переводит ошибки домена в Http коды
func writeDomainError(w http.ResponseWriter, err error) {
	var ve *model.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, ve.Msg)
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "Цитата не найдена")
	default:
		slog.Error("внутренняя ошибка", "err", err)
		writeError(w, http.StatusInternalServerError, "Что-то пошло не так, попробуйте ещё раз")
	}
}
