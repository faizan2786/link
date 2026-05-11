package rest

/*
 * this package contains all the handlers to serve Link shortener service over http
 */

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/faizan2786/link"
)

// a function to serve health check requests
func HealthCheckHandler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, "OK") // writes "OK" to the http response writer (with default status = "200")
}

// returns a handler to shorten urls
func ShortenHandler(lg *slog.Logger, sh *link.Shortener) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		// extract url and key (optional) from the request's body (i.e. form data)
		l := link.Link{
			RawURL: r.PostFormValue("url"),
			Key:    link.Key(r.PostFormValue("key")),
		}

		key, err := sh.Shorten(l)
		if err != nil {
			setHttpError(w, r, lg, err)
			return
		}

		// return status and the key
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, key)
	}
}

// returns a handler to resolve shorten [link.Link]s
func ResolveHandler(lg *slog.Logger, sh *link.Shortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key") // extract "key" wildcard from the path request
		lg.Info("key retrieved from the URL", "key", key)

		l, err := sh.Resolve(link.Key(key))
		if err != nil {
			setHttpError(w, r, lg, err)
			return
		}

		// return redirect response
		http.Redirect(w, r, l.RawURL, http.StatusFound)
	}
}

// returns a handler to update destination [link.Link]s
func UpdateHandler(lg *slog.Logger, sh *link.Shortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")     // extract key from the path
		url := r.PostFormValue("url") // extract new url from the form

		err := sh.Update(link.Key(key), link.Link{RawURL: url})
		if err != nil {
			setHttpError(w, r, lg, err)
		}

		// return the success status
		w.WriteHeader(http.StatusOK)
	}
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
