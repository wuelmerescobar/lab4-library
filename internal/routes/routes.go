package routes

import (
	"net/http"

	"github.com/wuelmerescobar/lab4-library/internal/handlers"
)

func SetupRoutes(mux *http.ServeMux) *http.ServeMux {
	if mux == nil {
		mux = http.NewServeMux()
	}

	mux.HandleFunc("/health", handlers.HealthHandler)

	// Optional: catch-all (ServeMux doesn't have true wildcard, but this helps some cases)
	mux.HandleFunc("/", handlers.NotFoundHandler)

	return mux
}
