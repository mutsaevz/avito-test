package httptransport

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

// loadOpenAPISpec читает api.yaml с диска (без go:embed — в embed нельзя указывать ../).
// Порядок путей:
// 1) OPENAPI_PATH из окружения (в Docker: /app/api.yaml)
// 2) api.yaml относительно текущей рабочей директории (локально из корня репозитория)
// 3) /app/api.yaml на случай запуска бинарника без переменной
func loadOpenAPISpec() ([]byte, error) {
	paths := make([]string, 0, 4)
	if p := strings.TrimSpace(os.Getenv("OPENAPI_PATH")); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, "api.yaml", "/app/api.yaml")

	var lastErr error
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err == nil {
			return b, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("openapi spec not found (tried %v): %w", paths, lastErr)
}

// OpenAPISpec отдаёт спецификацию OpenAPI 3 из файла, совпадающего с репозиторием (не дублируем YAML в коде).
func (h *Handler) OpenAPISpec(w http.ResponseWriter, r *http.Request) {
	_ = h
	_ = r
	b, err := loadOpenAPISpec()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "openapi spec unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(b)
}

// SwaggerDocs — Swagger UI; в браузере запрашивает /openapi.yaml с того же origin. JS/CSS — фиксированная версия с unpkg.
func (h *Handler) SwaggerDocs(w http.ResponseWriter, r *http.Request) {
	_ = h
	_ = r
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(swaggerUIPage))
}

const swaggerUIPage = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>Room Booking API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css" crossorigin="anonymous"/>
  <style>
    body { margin: 0; }
    #swagger-ui { max-width: 1460px; margin: 0 auto; }
    .swagger-ui .topbar { display: none; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js" crossorigin="anonymous"></script>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-standalone-preset.js" crossorigin="anonymous"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: window.location.origin + '/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
        layout: "StandaloneLayout",
        tryItOutEnabled: true
      });
    };
  </script>
</body>
</html>`
