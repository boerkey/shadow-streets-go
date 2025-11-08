package models

type BlackjackCard struct {
	Suit  string `json:"suit"`
	Value string `json:"value"`
}

type BlackjackDeck struct {
	Cards []BlackjackCard `json:"cards"`
} 