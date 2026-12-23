package health

import "net/http"

// Check reports that the public HTTP server is running.
// @Summary Проверить доступность сервиса
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {object} rest.errorResponse
// @Router /health [get]
func Check(_ *http.Request) (map[string]string, error) {
	return map[string]string{"status": "ok"}, nil
}
