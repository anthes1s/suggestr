package movies

import (
	_ "embed"
)

//go:embed sql/create_raw.sql
var sqlCreateRaw string
