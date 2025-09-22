package web

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
	"io"
	"fmt"
)




func simpleHtmlFile(writer http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFiles("./tamplates/simple.gohtml"))
	t.ExecuteTemplate(writer, "simple.gohtml", "Hello html template")
	
}

func TestTemplateHtmlFileTesting(t *testing.T){
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()
	
	simpleHtmlFile(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))

}

func TestTemplateHtmlFileServer(t *testing.T){
	
	
	
	
}

