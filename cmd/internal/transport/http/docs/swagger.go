package docs

import (
	"net/http"

	"github.com/swaggest/swgui/v5emb"
)

func RegisterSwagger(mux *http.ServeMux, docsDir string) {
	mux.Handle(
		"/openapi/",
		http.StripPrefix(
			"/openapi/",
			http.FileServer(http.Dir(docsDir)),
		),
	)

	mux.Handle(
		"/swagger/auth/",
		v5emb.New(
			"Auth API",
			"/openapi/auth/v1/auth.swagger.json",
			"/swagger/auth/",
		),
	)

	mux.Handle(
		"/swagger/document/",
		v5emb.New(
			"Document API",
			"/openapi/document/v1/document.swagger.json",
			"/swagger/document/",
		),
	)

	mux.Handle(
		"/swagger/link/",
		v5emb.New(
			"Link API",
			"/openapi/link/v1/link.swagger.json",
			"/swagger/link/",
		),
	)
}
