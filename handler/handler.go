// Package handler implements handlers
package handler

import (
	"net/http"

	"github.com/tavocg/sifeucr/middleware"
)

var mux = http.NewServeMux()

func Handler() http.Handler {
	return middleware.Stack(
		mux,
		middleware.Log,
		middleware.NotFound(http.HandlerFunc(notFound)),
	)
}
