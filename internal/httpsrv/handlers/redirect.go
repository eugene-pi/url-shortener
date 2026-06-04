package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type URLGetter interface {
	GetURL(ctx context.Context, alias string) (string, error)
}

func NewRedirectHandler(log *slog.Logger, getter URLGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fname := "RedirectHandler"
		log = log.With(
			slog.String("handler", fname), 
			slog.String("id", middleware.GetReqID(r.Context())))
		alias := chi.URLParam(r, "alias")
		log.Info("received request ", slog.String("alias", alias))
		url, err := getter.GetURL(r.Context(), alias)
		if err != nil {
			log.Error("Failed to get URL", slog.String("error", err.Error()))
			render.JSON(w, r, Error("URL not found"))
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
	}
}