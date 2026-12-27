package models

// SortOrder is the criterion by which TMDb sorts the results of a DiscoverQuery.
type SortOrder string

const (
	SortByRating     SortOrder = "vote_average.desc"
	SortByPopularity SortOrder = "popularity.desc"
)

// DiscoverQuery selects movies or shows that are included in a subscription of a streaming
// provider. Zero values of the optional fields mean "no filter".
type DiscoverQuery struct {
	Language    string
	Region      string // watch region of the providers
	ProviderIDs []int  // available on at least one of them
	SortBy      SortOrder

	MinRating float64 // optional
	MinVotes  int     // optional
	GenreID   int     // optional
	Year      int     // optional, release year, only for movies

	// Certifications limits the result to movies with at least one of these age ratings in
	// Region. Optional, only for movies.
	Certifications []string
}
