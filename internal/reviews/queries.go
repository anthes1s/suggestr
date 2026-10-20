package reviews

import (
	_ "embed"
)

var (
	//go:embed sql/create_review.sql
	sqlCreateReview string
	//go:embed sql/remove_review.sql
	sqlRemoveReview string
)
