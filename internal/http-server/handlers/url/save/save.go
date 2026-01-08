package save

import (
	resp "url-shortener/internal/lib/api/response"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/lib/random"
	"url-shortener/internal/storage"

	"log/slog"
	"net/http"

	"errors"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	URL      string `json:"url" validate:"required,url"`
	ShortURL string `json:"short_url,omitempty"`
}

type Response struct {
	resp.Response
	ShortURL string `json:"short_url,omitempty"`
}

type URLSaver interface {
	SaveURL(shortURL string, originalURL string) (int64, error)
}

const aliasLength = 6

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

		log.Info("request body decoded", slog.Any("request", req))

		if err := validator.New().Struct(req); err != nil {
			const errMsg = "invalid request"

			log.Error(errMsg, sl.Err(err))
			render.JSON(w, r, resp.Error(errMsg))

			return
		}

		alias := req.ShortURL
		if alias == "" {
			alias = random.NewRandomString(aliasLength)

			log.Info("generated alias", slog.String("alias", alias))
		}

		id, err := urlSaver.SaveURL(alias, req.URL)

		if err != nil {
			if errors.Is(err, storage.ErrURLExists) {
				const errMsg = "url already exists"

				log.Error(errMsg, sl.Err(err))
				render.JSON(w, r, resp.Error(errMsg))

				return
			}

			const errMsg = "failed to save url"

			log.Error(errMsg, sl.Err(err))
			render.JSON(w, r, resp.Error(errMsg))

			return
		}

		log.Info("url saved", slog.Int64("id", id))

		responseOk(w, r, alias)
	}
}

func responseOk(w http.ResponseWriter, r *http.Request, alias string) {
	render.JSON(w, r, Response{
		Response: resp.OK(),
		ShortURL: alias,
	})
}
