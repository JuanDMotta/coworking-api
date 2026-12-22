package httpx

import "net/http"

// Middleware envuelve un handler, por ejemplo para exigir una sesión.
type Middleware func(http.Handler) http.Handler
