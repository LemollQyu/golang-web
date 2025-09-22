//Serve file
// jika ingin menggunakan static file sesuia dengan apa yang diinginkan, bisa dengan func ini
// dengan ini bisa menentukan file mana yang ingin di utlis ke http responsenya


package web

import ( 
"testing"
"net/http"
_ "embed"
"fmt"
 )
 
 
 // handler logic unutk jika nama kosong masuk ke 404, jika ada masuk ke ok html
 
 func ServeFile(writer http.ResponseWriter, request *http.Request) {
 
 queryParam := request.URL.Query().Get("name")

	 if queryParam != "" {
		http.ServeFile(writer, request, "./resources/ok.html")
	 } else {
		http.ServeFile(writer, request, "./resources/notfound.html")
	 }
	
	
 }
 
 
 
 func TestServeFile(t *testing.T) {
	
	handlerServeFile := http.HandlerFunc(ServeFile)
	
 
 
	server := http.Server{
		Addr: "localhost:8080",
		Handler: handlerServeFile,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
 }
 
 



//go:embed resources/ok.html
var resourcesOk string

//go:embed resources/notfound.html
var resourcesNotFound string

func ServeFileEmbed(writer http.ResponseWriter, request *http.Request) {
	
	 if request.URL.Query().Get("name") != "" {
		fmt.Fprint(writer, resourcesOk)
	 } else {
		fmt.Fprint(writer, resourcesNotFound)
	 }

}

 func TestServeFileEmbed(t *testing.T) {
	
	handlerServeFileEmbed := http.HandlerFunc(ServeFileEmbed)
	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: handlerServeFileEmbed,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
 }





















 
 
 
 