package rest

/*
 * this package contains all the handlers to serve Link shortener service over http
 */

import (
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/faizan2786/link"
	"github.com/faizan2786/link/internal/httpio"
)

// a helper function to get a new [httpio.Responder]
func newResponder(lg *slog.Logger) *httpio.Responder {
	// define an error callback that responds with an http error
	err := func(err error) httpio.Handler {
		return func(w http.ResponseWriter, r *http.Request) httpio.Handler {
			setHttpError(w, r, lg, err)
			return nil // end the Hanlder chain
		}
	}
	return httpio.NewResponder(err)
}

// a function to serve health check requests
func HealthCheckHandler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, "OK") // writes "OK" to the http response writer (with default status = "200")
}

// returns a [httpio.Handler] to shorten urls
func ShortenHandler(lg *slog.Logger, sh *link.Shortener) http.Handler {
	// create a new Responder
	res := newResponder(lg)

	// [httpio.Handler] is a chainable [http.Handler]
	return httpio.Handler(
		func(w http.ResponseWriter, r *http.Request) httpio.Handler {
			mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			isJSON := mediaType == "application/json"

			var l link.Link
			if isJSON {
				// use a maxByteReader to limit the request to reading to 4KB
				limitReader := httpio.MaxBytesReader(w, r.Body, 4096)
				err := httpio.JsonDecoder(limitReader, &l)
				if err != nil {
					return res.Error("%w: %w", err, link.ErrBadRequest)
				}
			} else {
				l = link.Link{
					RawURL: r.PostFormValue("url"),
					Key:    link.Key(r.PostFormValue("key")),
				}
			}

			key, err := sh.Shorten(l)
			if err != nil {
				return res.Error("shortening: %w", err)
			}
			if isJSON {
				return res.Json(http.StatusCreated, map[string]link.Key{"key": key})
			}
			return res.Text(http.StatusCreated, string(key))
		},
	)
}

// returns a handler to resolve shorten [link.Link]s
func ResolveHandler(lg *slog.Logger, sh *link.Shortener) http.Handler {
	res := newResponder(lg)

	return httpio.Handler(
		func(w http.ResponseWriter, r *http.Request) httpio.Handler {
			key := r.PathValue("key") // extract "key" wildcard from the path request
			lg.Info("key retrieved from the URL", "key", key)

			l, err := sh.Resolve(link.Key(key))
			if err != nil {
				return res.Error("resolving: %w", err)
			}

			// return redirect response
			return res.Redirect(http.StatusFound, l.RawURL)
		},
	)
}

// returns a handler to update destination [link.Link]s
func UpdateHandler(lg *slog.Logger, sh *link.Shortener) http.Handler {
	res := newResponder(lg)

	return httpio.Handler(
		func(w http.ResponseWriter, r *http.Request) httpio.Handler {
			key := r.PathValue("key")     // extract key from the path
			url := r.PostFormValue("url") // extract new url from the form

			err := sh.Update(link.Key(key), link.Link{RawURL: url})
			if err != nil {
				return res.Error("updating: %w", err)
			}

			// return the success status
			w.WriteHeader(http.StatusOK)
			return nil
		},
	)
}

// sets a corresponding http error response based on the provided error
func setHttpError(w http.ResponseWriter, r *http.Request, lg *slog.Logger, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, link.ErrBadRequest):
		code = http.StatusBadRequest
	case errors.Is(err, link.ErrConflict):
		code = http.StatusConflict
	case errors.Is(err, link.ErrNotFound):
		code = http.StatusNotFound
	}

	// if the error is internal, log the error and return a generic error
	if code == http.StatusInternalServerError {
		lg.ErrorContext(r.Context(), "internal", "error", err.Error())
		err = link.ErrInternal
	} else {
		// log the error
		lg.ErrorContext(r.Context(), err.Error(), "code", strconv.Itoa(code))
	}

	// write the http error response
	http.Error(w, err.Error(), code)
}
