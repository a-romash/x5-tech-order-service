package system

import (
	"context"
	"io"
	"net/http"
	"time"
)

func Livez(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, "ok\n")
}

func Readyz(ping func(context.Context) error, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		err := ping(ctx)
		if err != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)

			return
		}

		_, _ = io.WriteString(w, "ok\n")
	}
}
