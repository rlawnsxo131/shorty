package middleware

import (
	"net/http"

	"github.com/go-chi/cors"
)

type CorsOptions cors.Options

func CORS(opts CorsOptions) func(http.Handler) http.Handler {
	corsOpts := cors.Options{
		AllowedOrigins:     []string{},
		AllowOriginFunc:    nil,
		AllowedMethods:     []string{},
		AllowedHeaders:     []string{},
		ExposedHeaders:     []string{},
		AllowCredentials:   false,
		MaxAge:             300, // Maximum value not ignored by any of major browsers
		OptionsPassthrough: false,
		Debug:              false,
	}
	if len(opts.AllowedOrigins) > 0 {
		corsOpts.AllowedOrigins = opts.AllowedOrigins
	}
	if len(opts.AllowedMethods) > 0 {
		corsOpts.AllowedMethods = opts.AllowedMethods
	}
	if len(opts.AllowedHeaders) > 0 {
		corsOpts.AllowedHeaders = opts.AllowedHeaders
	}
	if len(opts.ExposedHeaders) > 0 {
		corsOpts.ExposedHeaders = opts.ExposedHeaders
	}
	if opts.AllowOriginFunc != nil {
		corsOpts.AllowOriginFunc = opts.AllowOriginFunc
	}
	if opts.AllowCredentials {
		corsOpts.AllowCredentials = opts.AllowCredentials
	}
	if opts.OptionsPassthrough {
		corsOpts.OptionsPassthrough = opts.OptionsPassthrough
	}
	if opts.Debug {
		corsOpts.Debug = opts.Debug
	}
	if opts.MaxAge > 0 {
		corsOpts.MaxAge = opts.MaxAge
	}

	return cors.Handler(corsOpts)
}
