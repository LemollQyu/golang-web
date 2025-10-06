package web

import (
    "embed"
    "html/template"
)

//go:embed tamplates/*.gohtml
var templatesFS embed.FS

var MyTemplates = template.Must(template.ParseFS(templatesFS, "tamplates/*.gohtml"))
