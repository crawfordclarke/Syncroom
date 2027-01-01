package httpapi

import (
	"fmt"
	"net/http"
)

// return the local health status as json
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	fmt.Fprint(w, `{"status":"ok"}`)
}
