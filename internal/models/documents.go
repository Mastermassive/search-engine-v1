package models

type Document struct {
	ID      int
	Title   string
	Content string
}

var SampleDocument = Document{
	ID:      1,
	Title:   "Docker Introduction",
	Content: "Docker containers are portable",
}
