package movies

import (
	"github.com/anthes1s/suggestr/package/tmdb"
)

type Service struct {
	repository *Repository
	tmdb       *tmdb.TMDB
}
