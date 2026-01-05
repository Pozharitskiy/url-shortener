package save

import (
	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"

	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"golang.org/x/exp/slog"
)

type Request struct {
	URL       string `json:"url" validate:"required,url"`
	short_url string `json:"short_url,omitempty"`
}

type Response struct {
	resp.Response
	ShortURL string `json:"short_url,omitempty"`
}

type URLSaver interface {
	SaveURL(shortURL string, originalURL string) (int64, error)
}

func New(log *slog.Logger, urlSaver URLSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.save.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			const errMsg = "failed to decode request"

			log.Error(errMsg, sl.Err(err))
			render.JSON(w, r, resp.Error(errMsg))

			return
		}
	}
}
