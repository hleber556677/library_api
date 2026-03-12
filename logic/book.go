package logic

import "time"

type Book struct {
	Name        string
	Author      string
	Pages       int
	Has_Read    bool
	Time_Start  time.Time
	Time_Finish *time.Time
}

func New_Book(Name string, Author string, Pages int) Book {
	return Book{
		Name:        Name,
		Author:      Author,
		Pages:       Pages,
		Has_Read:    false,
		Time_Start:  time.Now(),
		Time_Finish: nil,
	}
}

func (b *Book) Complete() {
	completeTime := time.Now()

	b.Has_Read = true
	b.Time_Finish = &completeTime
}

func (b *Book) Uncomplete() {

	b.Has_Read = false
	b.Time_Finish = nil
}
