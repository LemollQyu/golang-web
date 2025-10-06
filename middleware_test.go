package web

import (
	"testing"
	"net/http"
	"fmt"
)

type LogMiddleware struct {
	Handler http.Handler
}

func (middleware *LogMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Sebelum di execute Handler")
	
	middleware.Handler.ServeHTTP(w, r)
	fmt.Println("Setelah di execute Handler")
}

func TestMiddleware(t *testing.T){

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		fmt.Println("Handle Execute")
		fmt.Fprint(w, "Hello Middleware")
	})
	
	mux.HandleFunc("/foo", func(w http.ResponseWriter, r *http.Request){
		fmt.Println("foo Execute")
		fmt.Fprint(w, "Hello foo")
	})
	
	logMiddleware := &LogMiddleware{
		Handler: mux,
	}
	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: logMiddleware,
	}

		err := server.ListenAndServe()
		if err != nil { panic(err) }
}