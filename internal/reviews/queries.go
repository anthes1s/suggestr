package reviews

import (
	_ "embed"
)

var (
	//go:embed sql/create_review.sql
	sqlCreateReview string
	//go:embed sql/remove_review.sql
	sqlRemoveReview string
	//go:embed sql/edit_review.sql
	sqlEditReview string
	//go:embed sql/get_all_by_movie_id.sql
	sqlGetAllByMovieID string
)
