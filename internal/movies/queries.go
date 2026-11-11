package movies

import (
	_ "embed"
)

var (
	//go:embed sql/create_raw.sql
	sqlCreateRaw string
	//go:embed sql/get_by_id.sql
	sqlGetByID string
)
