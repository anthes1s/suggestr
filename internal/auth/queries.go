package auth

import (
	_ "embed"
)

var (
	//go:embed sql/create_user.sql
	sqlCreateAndReturnUser string
	//go:embed sql/find_user_by_email.sql
	sqlFindUser string
)
