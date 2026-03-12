package api

import (
	"encoding/json"
	"time"
)

type Book_DTO struct {
	Name   string
	Author string
	Pages  int
}

// ///////////////////////////////////////////
type Error_DTO struct {
	Message string
	Time    time.Time
}

func (e Error_DTO) To_String() string {
	b, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}
	return string(b)
}

/////////////////////////////////////////////

type Complete_DTO struct {
	Completed bool
}
