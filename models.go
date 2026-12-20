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
