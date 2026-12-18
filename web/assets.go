package web

import "embed"

//go:embed index.html dist/app.js dist/app.css dist/app.js.LEGAL.txt
var Assets embed.FS
