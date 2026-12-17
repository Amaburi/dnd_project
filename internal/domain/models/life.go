package models

// SocialLife is saved with the same revision as the turn that caused it.
type SocialLife struct {
	Party    []string `json:"party" bson:"party"`
	Bonds    []Bond   `json:"bonds" bson:"bonds"`
	Log      []string `json:"log" bson:"log"`
	Arrivals int      `json:"arrivals" bson:"arrivals"`
	Exiles   []string `json:"exiles" bson:"exiles"`
}
type Bond struct {
	A     string `json:"a" bson:"a"`
	B     string `json:"b" bson:"b"`
	Score int    `json:"score" bson:"score"`
	Mood  string `json:"mood" bson:"mood"`
}
