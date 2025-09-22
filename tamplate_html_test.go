package web

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
	"io"
	"fmt"
)

//------
// Template
// HTML Tamplate html/tamplate
// dinamis, bagian {{ data_dinamis }} 
//------


func simpleHtml(writer http.ResponseWriter, r *http.Request) {
	templateHtml := `<html><body>{{.}}</body></html>`
	
	// versi manual
	//t, err := template.New("SIMPLE").Parse(templateHtml)
	//if err != nil {panic(err)}
	
	//versi err otomatis ke handle
	t := template.Must(template.New("SIMPLE").Parse(templateHtml))

	
	t.ExecuteTemplate(writer, "SIMPLE", "Hello HTML template")
}

func TestTemplateHtmlServer(t *testing.T){

	server := http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(simpleHtml),
	}
	
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}

func TestTemplateHtmlTesting(t *testing.T){
	
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()
	
	simpleHtml(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
	
}

