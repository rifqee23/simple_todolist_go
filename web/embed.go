package web

import (
	"embed"
	"html/template"
)

//go:embed templates/*.gohtml
var templates embed.FS
var Templates = template.Must(template.ParseFS(templates, "templates/*.gohtml"))
