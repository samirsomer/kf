package templates

import "embed"

// FS embeds all Kubernetes manifest templates so the compiled
// binary is fully self-contained (no external files needed at runtime).
//
//go:embed *.yaml.tmpl
var FS embed.FS
