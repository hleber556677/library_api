package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"library_api/logic"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	libraryList *logic.Library_List
}

func NewHTTPHandlers(LibraryList *logic.Library_List) *HTTPHandlers {
	return &HTTPHandlers{
		libraryList: LibraryList,
	}
}

/////////handlers///////////////

/*
pattern: /books
method:  POST
info:    JSON in HTTP request body

succeed:
  - status code:   201 Created
  - response body: JSON represent created Book

failed:
  - status code:   400, 409, 500, ...
  - response body: JSON with error + time
*/
func (h *HTTPHandlers) AddBook(w http.ResponseWriter, r *http.Request) {

	var kniga_dto Book_DTO

	if err := json.NewDecoder(r.Body).Decode(&kniga_dto); err != nil {
		err_dto := Error_DTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, err_dto.To_String(), http.StatusBadRequest)
		return
	}

	new_book := logic.Book{
		Name:       kniga_dto.Name,
		Author:     kniga_dto.Author,
		Pages:      kniga_dto.Pages,
		Has_Read:   false,
		Time_Start: time.Now(),
	}

	if err := h.libraryList.AddBook(new_book); err != nil {
		err_dto := Error_DTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, err_dto.To_String(), http.StatusBadRequest)
		return
	}

	b, err := json.MarshalIndent(new_book, "", "    ")
	if err != nil {
		w.WriteHeader(500)
		fmt.Println("failed to write response:", err)
		return
	}

	if _, err := w.Write(b); err != nil {
		w.WriteHeader(500)
		fmt.Println("failed to write JSON:", err)
		return
	}

}

///////////////////////////////////////////////////////////////////
/*
pattern: /books
method:  GET
info:    -

succeed:
  - status code: 200 Ok
  - response body: JSON represented found Book

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	book_list := h.libraryList.ListBooks()
	if len(book_list) == 0 {
		if _, err := w.Write([]byte("Список книг пуст!")); err != nil {
			fmt.Println("Failed to write http response:", err)
			return
		}
		return
	}

	b, err := json.MarshalIndent(book_list, "", "    ")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response")
		return
	}
}

///////////////////////////////////////////////////////////////////
/*
pattern: /books{name}
method:  PATCH
info: pattern + JSON in HTTP request body

succeed:
  - status code: 200 Ok
  - response body: JSON represented changed book

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) CompleteBook(w http.ResponseWriter, r *http.Request) {
	var complete_dto Complete_DTO

	if err := json.NewDecoder(r.Body).Decode(&complete_dto); err != nil {
		errDTO := Error_DTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.To_String(), 400)
		return
	}

	var (
		new_book logic.Book
		err      error
	)
	name := mux.Vars(r)["name"]

	if complete_dto.Completed {
		new_book, err = h.libraryList.CompleteBook(name)
	} else if !complete_dto.Completed {
		new_book, err = h.libraryList.UncompleteBook(name)
	}

	b, err := json.MarshalIndent(new_book, "", "    ")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write response:", err)
		return
	}
}

///////////////////////////////////////////////////////////////////

/*
pattern: /books?completed=true
method:  GET
info: query params

succeed:
  - status code: 200 Ok
  - response body: JSON represented list of completed Books

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) GetCompletedBooks(w http.ResponseWriter, r *http.Request) {
	completed_books := h.libraryList.ListCompleteBooks()
	b, err := json.MarshalIndent(completed_books, "", "    ")
	if err != nil {
		panic(err)
	}
	if _, err := w.Write(b); err != nil {
		w.WriteHeader(500)
		fmt.Println("Failed to write HTTP response:", err)
		return
	}
}

///////////////////////////////////////////////////////////////////

/*
pattern: /books?completed=false
method:  GET
info: query params

succeed:
  - status code: 200 Ok
  - response body: JSON represented list of uncompleted Books

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) GetUncompletedBooks(w http.ResponseWriter, r *http.Request) {
	completed_books := h.libraryList.ListUncompleteBooks()
	b, err := json.MarshalIndent(completed_books, "", "    ")
	if err != nil {
		panic(err)
	}
	if _, err := w.Write(b); err != nil {
		w.WriteHeader(500)
		fmt.Println("Failed to write HTTP response:", err)
		return
	}
}

///////////////////////////////////////////////////////////////////

/*
pattern: /books/{name}
method:  DELETE
info: -

succeed:
  - status code: 200 Ok
  - response body: -

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) HandlerDeleteBook(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	err := h.libraryList.DeleteBook(name)
	if err != nil {
		errDTO := Error_DTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, logic.ErrBookNotFound) {
			http.Error(w, errDTO.To_String(), 404)
		} else {
			http.Error(w, errDTO.To_String(), 500)
		}
		return
	}
}

///////////////////////////////////////////////////////////////////

/*
pattern: /books/{name}
method:  GET
info: pattern

succeed:
  - status code: 200 Ok
  - response body: JSON represent founded Book

failed:
  - status code: 400, 500, ...
  - response body: JSON with error + time
*/

func (h *HTTPHandlers) HandleGetBook(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	represented_book, err := h.libraryList.GetBook(name)

	if err != nil {
		errDTO := Error_DTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, logic.ErrBookNotFound) {
			http.Error(w, errDTO.To_String(), 404)

		} else {
			http.Error(w, errDTO.To_String(), 500)
		}
		return
	}

	b, err1 := json.MarshalIndent(represented_book, "", "    ")
	if err1 != nil {
		fmt.Println("Failed to converte json:", err)
		return
	}

	if _, err := w.Write(b); err != nil {
		w.WriteHeader(500)
		fmt.Println("Falied to write http response:", err)
		return
	}
}
