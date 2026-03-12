package main

import (
	"fmt"
	"library_api/api"
	"library_api/logic"
)

func main() {
	book_list := logic.NewList()
	http_handlers := api.NewHTTPHandlers(book_list)
	httpServer := api.NewHTTPServer(http_handlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}

}
