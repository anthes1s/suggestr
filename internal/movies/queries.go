package movies

import (
	_ "embed"
)

//go:embed sql/create_raw.sql
var sqlCreateRaw string

//go:embed sql/get_by_id.sql
var sqlGetById string
