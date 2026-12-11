package servermock

import (
	"net/http"
	"net/url"
	"slices"
)

type RouteParser[T any] func(req *http.Request) (T, error)

type RouteMatcher[T any] func(T) bool

type subRoute[T any] struct {
	matcher RouteMatcher[T]
	handler http.Handler
}

type SubRouter[T any] struct {
	parser    RouteParser[T]
	subRoutes []*subRoute[T]
	fallback  http.Handler
}

func SubRoutes[T any](parser RouteParser[T]) *SubRouter[T] {
	return &SubRouter[T]{
		parser: parser,
	}
}

func (s *SubRouter[T]) Route(matcher RouteMatcher[T], handler http.Handler, chain ...Link) *SubRouter[T] {
	for _, link := range slices.Backward(chain) {
		handler = link.Bind(handler)
	}

	s.subRoutes = append(s.subRoutes, &subRoute[T]{
		matcher: matcher,
		handler: handler,
	})

	return s
}

func (s *SubRouter[T]) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	v, err := s.parser(req)
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)

		_, _ = rw.Write([]byte(err.Error()))

		return
	}

	for _, route := range s.subRoutes {
		if route.matcher(v) {
			route.handler.ServeHTTP(rw, req)
			return
		}
	}

	if s.fallback != nil {
		s.fallback.ServeHTTP(rw, req)
		return
	}

	rw.WriteHeader(http.StatusNotFound)
}

func (s *SubRouter[T]) Fallback(fallback http.Handler) *SubRouter[T] {
	s.fallback = fallback

	return s
}

type SubRouterTyped[T any] struct {
	sub     *SubRouter[T]
	matcher func(name, value string) RouteMatcher[T]
}

func SubHeaderRoutes() *SubRouterTyped[http.Header] {
	return &SubRouterTyped[http.Header]{
		sub:     SubRoutes(Headers),
		matcher: matchHeader,
	}
}

func SubQueryRoutes() *SubRouterTyped[url.Values] {
	return &SubRouterTyped[url.Values]{
		sub:     SubRoutes(QueryParameters),
		matcher: matchParameter,
	}
}

func (s *SubRouterTyped[T]) Route(name, value string, handler http.Handler, chain ...Link) *SubRouterTyped[T] {
	s.sub.Route(s.matcher(name, value), handler, chain...)

	return s
}

func (s *SubRouterTyped[T]) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	v, err := s.sub.parser(req)
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)

		_, _ = rw.Write([]byte(err.Error()))

		return
	}

	for _, route := range s.sub.subRoutes {
		if route.matcher(v) {
			route.handler.ServeHTTP(rw, req)
			return
		}
	}

	if s.sub.fallback != nil {
		s.sub.fallback.ServeHTTP(rw, req)
		return
	}

	rw.WriteHeader(http.StatusNotFound)
}

func (s *SubRouterTyped[T]) Fallback(fallback http.Handler) *SubRouterTyped[T] {
	s.sub.Fallback(fallback)

	return s
}

func QueryParameters(req *http.Request) (url.Values, error) {
	return req.URL.Query(), nil
}

func matchParameter(name, value string) RouteMatcher[url.Values] {
	return func(values url.Values) bool {
		return values.Get(name) == value
	}
}

func Headers(req *http.Request) (http.Header, error) {
	return req.Header, nil
}

func matchHeader(name, value string) RouteMatcher[http.Header] {
	return func(values http.Header) bool {
		return values.Get(name) == value
	}
}
