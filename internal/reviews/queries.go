package reviews

import (
	_ "embed"
)

//go:embed sql/create_review.sql
var sqlCreateReview string
