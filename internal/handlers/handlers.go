package handlers

import (
	"net/http"

	jsonutil "github.com/wuelmerescobar/lab4-library/internal/json"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"message": "Community Library API is running",
	}
	_ = jsonutil.Success(w, data)
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	_ = jsonutil.Error(w, http.StatusNotFound, "route not found")
}
