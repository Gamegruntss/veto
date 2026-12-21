package main

type Title struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TitlesData struct {
	Titles []Title `json:"titles"`
}

type TitlesResponse struct {
	Data TitlesData `json:"data"`
}

type GraphQLError struct {
	Message string `json:"message"`
}

type GraphQLErrorResponse struct {
	Errors []GraphQLError `json:"errors"`
}

type Series struct {
	ID string `json:"id"`
}

type SeriesEdge struct {
	Node Series `json:"node"`
}

type AllSeries struct {
	Count        int          `json:"totalCount"`
	MatchHistory []SeriesEdge `json:"edges"`
}

type SeriesData struct {
	AllSeries AllSeries `json:"allSeries"`
}

type SeriesResponse struct {
	Data SeriesData `json:"data"`
}

type GameTeam struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Won   bool   `json:"won"`
	Score int    `json:"score"`
}

type MapInfo struct {
	Name string `json:"name"`
}

type Game struct {
	Finished bool       `json:"finished"`
	Map      MapInfo    `json:"map"`
	Teams    []GameTeam `json:"teams"`
}

type SeriesState struct {
	Valid    bool       `json:"valid"`
	Finished bool       `json:"finished"`
	Games    []Game     `json:"games"`
	Teams    []GameTeam `json:"teams"`
}

type SeriesStateData struct {
	SeriesState SeriesState `json:"seriesState"`
}

type SeriesStateResponse struct {
	Data SeriesStateData `json:"data"`
}
