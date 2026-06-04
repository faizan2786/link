package traceid

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

// a utility package to generate, fetch and log trace-ids

const contextKey = "traceid" // key for context Value
const logKey = "trace_id"    // key for traceid value in the log

// returns a new traceid
func New() string {
	return uuid.New().String()
}

// returns a new context with traceid as a context Value
func WithContext(ctx context.Context, id string) context.Context {
	// check if given context already has the traceid, add if it doesn't
	if _, ok := FromContext(ctx); !ok {
		return context.WithValue(ctx, contextKey, id)
	}
	return ctx
}

func FromContext(ctx context.Context) (string, bool) {
	val := ctx.Value(contextKey)
	// get the string value (using type assertion)
	id, ok := val.(string)
	return id, ok
}

// an http middleware to insert trace id in the request's context
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// generate a context with trace id
		ctx := WithContext(r.Context(), New())

		// clone the request with new context
		r = r.Clone(ctx)

		// call the next handler
		next.ServeHTTP(w, r)
	})
}

// a Logger middleware that enriches every log record with a trace id from given context
// (similar to a http middleware defined above)

// define a custom log handler that wraps (i.e. embeds) slog.Handler
// and inserts trace id in the log record before calling the native handler
type LogHandler struct {
	slog.Handler
	key string // key for the traceid logging
}

// returns a new [LogHandler]
func NewLogHandler(h slog.Handler) *LogHandler {
	return &LogHandler{
		Handler: h,
		key:     logKey,
	}
}

// method overrides
func (lh *LogHandler) Handle(ctx context.Context, r slog.Record) error {
	id, ok := FromContext(ctx)
	if ok {
		r = r.Clone() // make a deep copy to avoid changing the original handler
		r.AddAttrs(slog.String(lh.key, id))
	}
	return lh.Handler.Handle(ctx, r)
}

func (lh *LogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return NewLogHandler(lh.Handler.WithAttrs(attrs))
}

func (lh *LogHandler) WithGroup(name string) slog.Handler {
	return NewLogHandler(lh.Handler.WithGroup(name))
}
