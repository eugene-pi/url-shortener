package handlers

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/eugene-pi/url-shortener/internal/alias"
	"github.com/eugene-pi/url-shortener/internal/storage"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

const maxAliasRetries = 5

type URLSaver interface {
    SaveURL(ctx context.Context, url, alias string) error
}

type Request struct {
    URL   string `json:"url" validate:"required,url"`
    Alias string `json:"alias,omitempty"`
}

type SaveResponse struct {
    Response
    Alias string `json:"alias"`
}

func NewSaveHandler(log *slog.Logger, saver URLSaver) http.HandlerFunc {
	
	return func(w http.ResponseWriter, r *http.Request) {
		fname := "SaveHandler"
		log = log.With(
			slog.String("handler", fname), 
			slog.String("id", middleware.GetReqID(r.Context())))

		var req Request
		err := render.DecodeJSON(r.Body, &req)
		if errors.Is(err, io.EOF) {
			log.Error("Request body is empty", slog.String("error", err.Error()))
			render.JSON(w, r, Error("Request body is empty"))
			return
		}
		if err != nil {
			log.Error("Failed to decode request body", slog.String("error", err.Error()))
			render.JSON(w, r, Error("Invalid request body"))
			return
		}
		log.Info("received request ", slog.Any("req", req))
		
		a := req.Alias
		if a != "" {
			err = saver.SaveURL(r.Context(), req.URL, a)
			if errors.Is(err, storage.ErrAlreadyExists) {
				log.Error("alias already taken", slog.String("alias", a))
				render.JSON(w, r, Error("alias already exists"))
				return
			}
			if err != nil {
				log.Error("failed to save URL", slog.String("error", err.Error()))
				render.JSON(w, r, Error("failed to save URL"))
				return
			}
		} else {
			var saved bool
			for range maxAliasRetries {
				a = alias.New()
				err = saver.SaveURL(r.Context(), req.URL, a)
				if err == nil {
					saved = true
					break
				}
				if !errors.Is(err, storage.ErrAlreadyExists) {
					log.Error("failed to save URL", slog.String("error", err.Error()))
					render.JSON(w, r, Error("failed to save URL"))
					return
				}
				log.Warn("alias collision, retrying", slog.String("alias", a))
			}
			if !saved {
				log.Error("failed to generate unique alias after retries")
				render.JSON(w, r, Error("failed to generate alias, please try again"))
				return
			}
		}
		log.Info("URL saved successfully", slog.String("alias", a))
		render.JSON(w, r, SaveResponse{
			Response: OK(),
			Alias:    a,
		})
	}
}