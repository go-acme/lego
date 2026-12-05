package servermock

import (
	"net/http"
	"slices"
)

type RequestMatcher interface {
	Match(req *http.Request, value string) bool
}

type SubRouter struct {
	matcher   RequestMatcher
	subRoutes []*subRoute
	fallback  http.Handler
}

// SubRoutes handles sub routing based on [RequestMatcher].
func SubRoutes(matcher RequestMatcher) *SubRouter {
	return &SubRouter{
		matcher: matcher,
	}
}

// SubRoutesHeader handles sub routing based on the value of a header.
func SubRoutesHeader(name string) *SubRouter {
	return &SubRouter{
		matcher: &headerMatcher{name: name},
	}
}

// SubRoutesQuery handles sub routing based on the value of a query parameter.
func SubRoutesQuery(name string) *SubRouter {
	return &SubRouter{
		matcher: &queryMatcher{name: name},
	}
}

func (s *SubRouter) Route(val string, handler http.Handler, chain ...Link) *SubRouter {
	for _, link := range slices.Backward(chain) {
		handler = link.Bind(handler)
	}

	s.subRoutes = append(s.subRoutes, &subRoute{
		value:   val,
		handler: handler,
	})

	return s
}

func (s *SubRouter) WithFallback(fallback http.Handler) *SubRouter {
	s.fallback = fallback

	return s
}

func (s *SubRouter) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	for _, route := range s.subRoutes {
		if s.matcher.Match(req, route.value) {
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

type subRoute struct {
	value   string
	handler http.Handler
}

type headerMatcher struct {
	name string
}

func (m *headerMatcher) Match(req *http.Request, value string) bool {
	return req.Header.Get(m.name) == value
}

type queryMatcher struct {
	name string
}

func (m *queryMatcher) Match(req *http.Request, value string) bool {
	return req.URL.Query().Get(m.name) == value
}
