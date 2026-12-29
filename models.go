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
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Won     bool     `json:"won"`
	Score   int      `json:"score"`
	Players []Player `json:"players"`
}

type MapInfo struct {
	Name string `json:"name"`
}

type Game struct {
	ID             string     `json:"id"`
	SequenceNumber int        `json:"sequenceNumber"`
	Finished       bool       `json:"finished"`
	Map            MapInfo    `json:"map"`
	Teams          []GameTeam `json:"teams"`
}

type SeriesState struct {
	Valid    bool           `json:"valid"`
	Finished bool           `json:"finished"`
	Games    []Game         `json:"games"`
	Teams    []GameTeam     `json:"teams"`
	Draft    []DraftActions `json:"draftActions"`
}

type SeriesStateData struct {
	SeriesState SeriesState `json:"seriesState"`
}

type SeriesStateResponse struct {
	Data SeriesStateData `json:"data"`
}

type DraftActions struct {
	ID             string    `json:"id"`
	Type           string    `json:"type"`
	SequenceNumber string    `json:"sequenceNumber"`
	Maps           Draftable `json:"draftable"`
	Teams          Drafter   `json:"drafter"`
}

type Draftable struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type Drafter struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Player struct {
	ID       string    `json:"id"`
	Username string    `json:"name"`
	Agent    Character `json:"character"`
}

type Character struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CoverageSummary struct {
	TotalSeries             int
	UnreliableSeries        int
	SeriesWithVetoData      int
	TotalMaps               int
	MapsWithCompositionData int
}
