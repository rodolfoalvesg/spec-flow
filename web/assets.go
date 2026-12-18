package web

import "embed"

//go:embed index.html dist/app.js dist/app.css
var Assets embed.FS
