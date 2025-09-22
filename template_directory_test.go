package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"io"
	"html/template"
	"fmt"
)

// langkah baik unutk menggunakan template itu disimpan di satu directory, kemudian directory itu di load semua isi file filenya, sehingga tidak perlu panggil satu satu

func TemplateDirectory(writer http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseGlob("./tamplates/*.gohtml"))
	
	t.ExecuteTemplate(writer, "simple.gohtml", "Hello html template directory")
}

func TestTemplateDirectoryTesting(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	TemplateDirectory(recorder, request)
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
}

func TestTemplateDirectoryServer(t *testing.T) {
	server := http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(TemplateDirectory),
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}

