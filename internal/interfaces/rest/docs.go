package rest

import "net/http"

// docsHTML es una página de Swagger UI que carga el contrato servido en
// /openapi.yaml. La interfaz se descarga de un CDN; el contrato es el mismo
// que embebe el servicio, así que la documentación nunca se desfasa del código.
const docsHTML = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Sentrya IoT Monitoring - API</title>
  <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.17.14/swagger-ui.min.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.17.14/swagger-ui-bundle.min.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "/openapi.yaml",
      dom_id: "#swagger-ui",
      persistAuthorization: true
    });
  </script>
</body>
</html>`

// Docs sirve la interfaz Swagger UI. Es pública, igual que /openapi.yaml:
// las llamadas de prueba siguen exigiendo el token Bearer del IAM.
func Docs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsHTML))
}
