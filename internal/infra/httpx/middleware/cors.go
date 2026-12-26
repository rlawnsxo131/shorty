package middleware

import (
	"net/http"

	"github.com/go-chi/cors"
)

type CorsOptions cors.Options

func CORS(opts CorsOptions) func(http.Handler) http.Handler {
	corsOpts := cors.Options(opts)
	return cors.Handler(corsOpts)
}
