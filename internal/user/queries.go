package user

import (
	_ "embed"
)

var (
	//go:embed sql/add_user_movie.sql
	sqlAddMovie string
	//go:embed sql/get_user_movies.sql
	sqlGetUserMovies string
	//go:embed sql/remove_user_movie.sql
	sqlRemoveUserMovie string
	//go:embed sql/update_user_movie_status.sql
	sqlUpdateUserMovieStatus string
	//go:embed sql/get_user_profile.sql
	sqlGetUserProfile string
	//go:embed sql/edit_user_profile.sql
	sqlEditProfile string
	//go:embed sql/create_recommendation.sql
	sqlCreateRecommendation string
	//go:embed sql/get_recommendations.sql
	sqlGetRecommendations string
	//go:embed sql/update_recommendation_status.sql
	sqlUpdateRecommendationStatus string
	//go:embed sql/get_oldest_pending_recommendation.sql
	sqlGetOldestPendingRecommendation string
)
