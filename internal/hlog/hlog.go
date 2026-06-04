// a middleware utility package to log http requests
package hlog

import (
	"log/slog"
	"net/http"
	"slices"
	"time"
)

type MiddlewareFunc func(http.Handler) http.Handler

func MiddlewareWithLogging(lg *slog.Logger) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				// call the next request handler
				res := RecordResponse(next, w, r)

				// log the request
				lg.LogAttrs(
					r.Context(),
					slog.LevelInfo,
					"request",
					slog.Any("url", r.URL),
					slog.String("method", r.Method),
					slog.Duration("duration", res.Duration),
					slog.Int("status", res.StatusCode),
				)
			},
		)
	}
}

// define middleware(s) to record response metrics

// Interceptor intercepts http status code from server
// (it embeds a ResponseWriter and overrides its WriteHeader method )
type Interceptor struct {
	http.ResponseWriter
	OnWriteHeader func(code int) // a user provided callback
}

// override WriteHeader method of the [http.ResponseWriter]
// to call the OnWriteHeader call back before writing
func (ic *Interceptor) WriteHeader(code int) {
	if ic.OnWriteHeader != nil {
		ic.OnWriteHeader(code)
	}
	ic.ResponseWriter.WriteHeader(code)
}

// Unwrap returns the underlying [http.ResponseWriter]
func (ic *Interceptor) Unwrap() http.ResponseWriter {
	return ic.ResponseWriter
}

// a helper to get a middleware that captures the http status code of a request
func StatusCode(statusCode *int) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*statusCode = http.StatusOK // set the default response
			// define an interceptor with OnWriteHeader method that sets response code to the provided variable
			ic := Interceptor{
				ResponseWriter: w,
				OnWriteHeader: func(code int) {
					*statusCode = code
				},
			}
			next.ServeHTTP(&ic, r)
		})
	}
}

// a helper to get a middleware that calculates the http response duration.
// Not concurrency safe and hence each caller should pass a new duration pointer to this function
// to avoid any race condition
func Duration(d *time.Duration) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// calculate the response duration for given handler
			start := time.Now()
			defer func() { *d = time.Since(start) }()
			next.ServeHTTP(w, r)
		})
	}
}

// Response defines metrics for recording response stats via middlewares
type Response struct {
	Duration   time.Duration // request duration
	StatusCode int           // status code
}

// RecordResponse takes an http handler and wraps it in various middlewares,
// each recording a specific response metric for an http request e.g. a Duration middleware
func RecordResponse(h http.Handler, w http.ResponseWriter, r *http.Request) Response {
	var res Response

	// prepare a list of middlewares for each response metric
	mids := []MiddlewareFunc{
		Duration(&res.Duration),
		StatusCode(&res.StatusCode),
	}

	// wrap the given handler and chain the middlewares
	for _, wrap := range slices.Backward(mids) {
		h = wrap(h)
	}
	h.ServeHTTP(w, r)
	return res
}
