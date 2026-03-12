package logic

import "errors"

var ErrBookAlreadyExists = errors.New("Book already exists")
var ErrBookNotFound = errors.New("Book not found")
