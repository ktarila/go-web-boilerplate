package domain

// Choice is one option of a list.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Find is what a combo box asks: the choices holding the words typed, or the
// one already made (Picked), whose name it needs.
type Find struct {
	Search, Picked string
	Limit          int32
}
