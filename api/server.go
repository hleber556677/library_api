package api

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandler *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandler,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()
	router.Path("/books").Methods("POST").HandlerFunc(s.httpHandlers.AddBook)
	router.Path("/books/{name}").Methods("PATCH").HandlerFunc(s.httpHandlers.CompleteBook)
	router.Path("/books").Methods("GET").Queries("completed", "true").HandlerFunc(s.httpHandlers.GetCompletedBooks)
	router.Path("/books").Methods("GET").Queries("completed", "false").HandlerFunc(s.httpHandlers.GetUncompletedBooks)
	router.Path("/books").Methods("GET").HandlerFunc(s.httpHandlers.GetAllBooks)
	router.Path("/books/{name}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandlerDeleteBook)
	router.Path("/books/{name}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetBook)

	if err := http.ListenAndServe("127.0.0.1:9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
