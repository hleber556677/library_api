package logic

import "sync"

type Library_List struct {
	books map[string]Book
	mtx   sync.RWMutex
}

func NewList() *Library_List {
	return &Library_List{
		books: make(map[string]Book),
	}
}

func (l *Library_List) AddBook(book Book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.books[book.Name]; ok {
		return ErrBookAlreadyExists
	}

	l.books[book.Name] = book
	return nil
}

func (l *Library_List) ListBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	m := make(map[string]Book, len(l.books))
	for k, v := range l.books {
		m[k] = v
	}
	return m
}

func (l *Library_List) ListCompleteBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	m := make(map[string]Book)
	for k, v := range l.books {
		if v.Has_Read {
			m[k] = v
		}
	}

	return m
}

func (l *Library_List) ListUncompleteBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	m := make(map[string]Book)
	for k, v := range l.books {
		if !v.Has_Read {
			m[k] = v
		}
	}

	return m
}

func (l *Library_List) CompleteBook(Name string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.books[Name]
	if !ok {
		return Book{}, ErrBookNotFound
	}
	book.Complete()

	l.books[Name] = book

	return book, nil
}

func (l *Library_List) UncompleteBook(Name string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.books[Name]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	book.Uncomplete()

	l.books[Name] = book

	return book, nil

}

func (l *Library_List) DeleteBook(Name string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	_, ok := l.books[Name]

	if !ok {
		return ErrBookNotFound
	}

	delete(l.books, Name)
	return nil

}

func (l *Library_List) GetBook(Name string) (Book, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	book, ok := l.books[Name]

	if !ok {
		return Book{}, ErrBookNotFound
	}

	return book, nil
}
