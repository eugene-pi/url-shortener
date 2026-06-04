package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"github.com/eugene-pi/url-shortener/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)	

type URLRemover interface {
	RemoveURL(ctx context.Context, alias string) error
}

func NewRemoveHandler(log *slog.Logger, remover URLRemover) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fname := "RemoveHandler"
		log = log.With(
			slog.String("handler", fname), 
			slog.String("id", middleware.GetReqID(r.Context())))
		alias := chi.URLParam(r, "alias")
		err := remover.RemoveURL(r.Context(), alias)
		if errors.Is(err, storage.ErrNotFound) {
			log.Error("URL not found", slog.String("error", err.Error()))
			render.JSON(w, r, Error("URL not found"))
			return
		}
		if err != nil {
			log.Error("Failed to remove URL", slog.String("error", err.Error()))
			render.JSON(w, r, Error("Failed to remove URL"))
			return
		}
		log.Info("URL removed successfully", slog.String("alias", alias))
		render.JSON(w, r, OK())
	}
}