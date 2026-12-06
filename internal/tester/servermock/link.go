package servermock

import "net/http"

// Link represents a middleware interface, enabling middleware chaining.
type Link interface {
	Bind(next http.Handler) http.Handler
}

// LinkFunc defines a function type [Link].
type LinkFunc func(next http.Handler) http.Handler

func (f LinkFunc) Bind(next http.Handler) http.Handler {
	return f(next)
}
