package models

type Currency struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type CountryResponsePayload struct {
	Name        string     `json:"name"`
	Capital     string     `json:"capital"`
	Region      string     `json:"region"`
	Population  int        `json:"population"`
	Currencies  []Currency `json:"currencies"`
	Flag        string     `json:"flag"`
	Independent bool       `json:"independent"`
}
