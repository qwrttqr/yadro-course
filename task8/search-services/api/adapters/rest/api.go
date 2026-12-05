package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"yadro.com/course/api/core"
)

func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestCtx := r.Context()
		replies := make(map[string]string, len(pingers))

		for name, pinger := range pingers {
			if requestCtx.Err() != nil {
				return
			}

			pingCtx, cancel := context.WithTimeout(requestCtx, 5*time.Second)
			err := pinger.Ping(pingCtx)
			cancel()

			if err != nil {
				replies[name] = "unavailable"
				log.ErrorContext(requestCtx, "service ping failed", "service", name, "error", err)
				continue
			}

			replies[name] = "ok"
		}

		if requestCtx.Err() != nil {
			return
		}

		response := struct {
			Replies map[string]string `json:"replies"`
		}{Replies: replies}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.ErrorContext(requestCtx, "writing ping response failed", "error", err)
		}
	}
}

type Authenticator interface {
	Login(user, password string) (string, error)
}

func NewLoginHandler(log *slog.Logger, auth Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var credentials struct {
			Name     string `json:"name"`
			Password string `json:"password"`
		}

		if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
			http.Error(w, "invalid login request", http.StatusBadRequest)
			return
		}

		token, err := auth.Login(credentials.Name, credentials.Password)
		if err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := w.Write([]byte(token)); err != nil {
			log.ErrorContext(r.Context(), "writing logic response failed", "error", err)
		}
	}
}

func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestCtx := r.Context()
		err := updater.Update(requestCtx)
		if requestCtx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, core.ErrAlreadyExists) {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			log.ErrorContext(requestCtx, "call update failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestCtx := r.Context()
		statsCtx, cancel := context.WithTimeout(requestCtx, 5*time.Second)
		stats, err := updater.Stats(statsCtx)
		cancel()
		if requestCtx.Err() != nil {
			return
		}
		if err != nil {
			log.ErrorContext(requestCtx, "call update failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		response := struct {
			WordsTotal    int `json:"words_total"`
			WordsUnique   int `json:"words_unique"`
			ComicsFetched int `json:"comics_fetched"`
			ComicsTotal   int `json:"comics_total"`
		}{
			WordsTotal:    stats.WordsTotal,
			WordsUnique:   stats.WordsUnique,
			ComicsFetched: stats.ComicsFetched,
			ComicsTotal:   stats.ComicsTotal,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.ErrorContext(statsCtx, "writing ping response failed", "error", err)
		}
	}
}

func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestCtx := r.Context()
		statusCtx, cancel := context.WithTimeout(requestCtx, 5*time.Second)
		status, err := updater.Status(statusCtx)
		cancel()
		if requestCtx.Err() != nil {
			return
		}
		if err != nil {
			log.ErrorContext(requestCtx, "call update failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		response := struct {
			Status string `json:"status"`
		}{
			Status: string(status),
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.ErrorContext(statusCtx, "writing ping response failed", "error", err)
		}
	}
}

func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		err := updater.Drop(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.ErrorContext(ctx, "drop comics failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func NewSearchWordsHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limitNum := 10
		query := r.URL.Query()
		if query.Has("limit") {
			parsed, err := strconv.ParseInt(query.Get("limit"), 10, 32)
			if err != nil {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			limitNum = int(parsed)
		}
		if limitNum < 0 || limitNum > 10000 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		phrase := r.URL.Query().Get("phrase")

		if phrase == "" {
			http.Error(w, "invalid phrase", http.StatusBadRequest)
			return
		}
		reqCtx := r.Context()
		res, err := searcher.SearchWords(reqCtx, phrase, limitNum)
		if reqCtx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, core.ErrBadArguments) {
				http.Error(w, "invalid search parameters", http.StatusBadRequest)
				return
			}
			log.ErrorContext(reqCtx, "search comics failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		type comicsMeta struct {
			Id  int    `json:"id"`
			Url string `json:"url"`
		}
		comicsMetas := make([]comicsMeta, 0, res.Total)

		for _, entry := range res.Results {
			comicsMetas = append(comicsMetas, comicsMeta{
				Id:  entry.ID,
				Url: entry.URL,
			})
		}

		response := struct {
			Comics []comicsMeta `json:"comics"`
			Total  int          `json:"total"`
		}{
			Comics: comicsMetas,
			Total:  int(res.Total),
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.ErrorContext(reqCtx, "writing ping response failed", "error", err)
		}
	}
}

func NewSearchIndexHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limitNum := 10
		query := r.URL.Query()
		if query.Has("limit") {
			parsed, err := strconv.ParseInt(query.Get("limit"), 10, 32)
			if err != nil {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			limitNum = int(parsed)
		}
		if limitNum < 0 || limitNum > 10000 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		phrase := r.URL.Query().Get("phrase")

		if phrase == "" {
			http.Error(w, "invalid phrase", http.StatusBadRequest)
			return
		}
		reqCtx := r.Context()
		res, err := searcher.SearchIndex(reqCtx, phrase, limitNum)
		if reqCtx.Err() != nil {
			return
		}
		if err != nil {
			if errors.Is(err, core.ErrBadArguments) {
				http.Error(w, "invalid search parameters", http.StatusBadRequest)
				return
			}
			log.ErrorContext(reqCtx, "search comics failed", "error", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		type comicsMeta struct {
			Id  int    `json:"id"`
			Url string `json:"url"`
		}
		comicsMetas := make([]comicsMeta, 0, res.Total)

		for _, entry := range res.Results {
			comicsMetas = append(comicsMetas, comicsMeta{
				Id:  entry.ID,
				Url: entry.URL,
			})
		}

		response := struct {
			Comics []comicsMeta `json:"comics"`
			Total  int          `json:"total"`
		}{
			Comics: comicsMetas,
			Total:  int(res.Total),
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.ErrorContext(reqCtx, "writing ping response failed", "error", err)
		}
	}
}
