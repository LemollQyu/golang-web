//Error handler
// kadang ketika error itu akan panic nah itu buat aplikasi jadi berhenti, mulai dari itu dengan handling ini, error bisa akan di tangani

package web

import (
	"testing"
	"net/http"
	"fmt"
)

type LogMiddleware1 struct {
	Handler http.Handler
}

func (middleware1 *LogMiddleware1) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Sebelum di execute Handler")
	
	middleware1.Handler.ServeHTTP(w, r)
	fmt.Println("Setelah di execute Handler")
}

type ErrorHandler struct {
	Handler http.Handler
}

func (handler *ErrorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
	
	err := recover()
	fmt.Println("Recover : ", err)
	if err != nil {
	fmt.Println("Terjadi Error")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Error : %s ", err)
	}
}()
	handler.Handler.ServeHTTP(w, r)
}


func TestMiddleware1(t *testing.T){

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		fmt.Println("Handle Execute")
		fmt.Fprint(w, "Hello Middleware")
	})
	
	mux.HandleFunc("/foo", func(w http.ResponseWriter, r *http.Request){
		fmt.Println("foo Execute")
		fmt.Fprint(w, "Hello foo")
	})
	
	mux.HandleFunc("/err-panic", func(w http.ResponseWriter, r *http.Request){
		panic("error")
	})
	
	// jadi misal handler pertama tidak bisa menangani req nya maka akan di handle di handler kedua
	// pakainya server akan manggil handle kedua, dan di handle kedua itu, akan manggil handle ke 1
	
	// handler ini akan mengeksekusi 1
	
	logMiddleware1 := &LogMiddleware1{
		Handler: mux,
	}
	
	// handler ini akan mengeksekusi 2
	
	errorHandler := &ErrorHandler{
		Handler: logMiddleware1,
	}
	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: errorHandler,
	}

		err := server.ListenAndServe()
		if err != nil { panic(err) }
}
