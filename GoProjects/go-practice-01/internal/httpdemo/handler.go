package httpdemo

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxJSONSize = 1 << 20 // 1 МиБ

type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

// NewHandler создаёт маршрутизатор, который можно тестировать без реального порта.
func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.List())
	})

	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "требуется Content-Type: application/json", http.StatusUnsupportedMediaType)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxJSONSize)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input createTaskRequest
		if err := decoder.Decode(&input); err != nil {
			var sizeErr *http.MaxBytesError
			if errors.As(err, &sizeErr) {
				http.Error(w, "слишком большое тело", http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "некорректный JSON", http.StatusBadRequest)
			}
			return
		}

		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			var sizeErr *http.MaxBytesError
			if errors.As(err, &sizeErr) {
				http.Error(w, "слишком большое тело", http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "в теле должен быть один JSON-документ", http.StatusBadRequest)
			}
			return
		}

		task, err := store.Add(input.Title, input.Priority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeJSON(w, http.StatusCreated, task)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
