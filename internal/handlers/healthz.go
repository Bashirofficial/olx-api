package handlers

import (
	"net/http"
)

// Capital 'H' in 'Health' makes it exported and accessible from other packages ie it makes it public. If it were lowercase, it would be unexported and only accessible within the same package.
func Health(w http.ResponseWriter, r *http.Request) {

	// Order of Header and WriteHeader matters. WriteHeader must be called before writing the body.
	// Once Header is flushed or written, it cannot be modified. So, set the header first, then call WriteHeader, and finally write the body.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"OK"}`)) // Normal string converts to []byte automatically
}
