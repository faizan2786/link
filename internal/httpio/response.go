package httpio

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// package consisting of utility pertaining to http I/O operations

// Handler is a chainable [http.Handler]
type Handler func(w http.ResponseWriter, r *http.Request) Handler

// implement http.Handler interface
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	next := h(w, r)
	if next != nil {
		next.ServeHTTP(w, r)
	}
}

// define a struct type that provides a collection of pre-defined task-specific handlers

type Responder struct {
	err func(error) Handler
}

func NewResponder(f func(error) Handler) *Responder {
	return &Responder{
		err: f,
	}
}

// define helper [Handler]s...

// http Error responder
func (res Responder) Error(errStr string, args ...any) Handler {
	return res.err(fmt.Errorf(errStr, args...))
}

// http text responder
func (Responder) Text(code int, msg string) Handler {
	return func(w http.ResponseWriter, r *http.Request) Handler {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(code)
		fmt.Fprint(w, msg)
		return nil // return nil to end the chain after successful response writing
	}
}

// http redirect responder
func (Responder) Redirect(code int, url string) Handler {
	return func(w http.ResponseWriter, r *http.Request) Handler {
		http.Redirect(w, r, url, code)
		return nil // return nil to end the chain
	}
}

// A Json responder and decoder

func (rp Responder) Json(code int, msg any) Handler {
	return func(w http.ResponseWriter, r *http.Request) Handler {
		data, err := json.Marshal(msg)
		if err != nil {
			return rp.Error("Json marshalling: %w", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		w.Write(data)
		return nil
	}
}
