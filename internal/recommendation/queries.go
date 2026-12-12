package recommendation

import (
	_ "embed"
)

var (
	//go:embed sql/create_recommendation.sql
	sqlCreateRecommendation string
	//go:embed sql/get_recommendations.sql
	sqlGetRecommendations string
	//go:embed sql/update_recommendation_status.sql
	sqlUpdateRecommendationStatus string
	//go:embed sql/get_oldest_pending_recommendation.sql
	sqlGetOldestPendingRecommendation string
)
