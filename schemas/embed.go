package schemas

import _ "embed"

//go:embed manifest.schema.json
var Manifest string

//go:embed storage.sql
var Storage string
