package model

type Blip struct {
	X           int    `json:"x" yaml:"x"`
	Y           int    `json:"y" yaml:"y"`
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description" yaml:"description"`
}

type Manifest struct {
	Height int    `json:"height" yaml:"height"`
	Width  int    `json:"width" yaml:"width"`
	Blips  []Blip `json:"blips" yaml:"blips"`
}
