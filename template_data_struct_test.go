package web

import (
	"html/template"
	"net/http"
	"testing"
	"time"
	"fmt"
	"io"
	"net/http/httptest"
	
)

func TemplateData(writer http.ResponseWriter, r *http.Request){
	t := template.Must(template.ParseFiles("./tamplates/name.gohtml"))
	
	now := time.Now()
	formatted := now.Format("02/01/2006")
	
	data := map[string]interface{}{
		"Title": "Template data",
		"Name":  "Maharani Nabila Putri",
		"Date":  formatted,
		"Address": map[string]string{
			"Street": "Jl. Duduhan No. 123",
		},
	}


	// masukan banyak data secara dinamis
	t.ExecuteTemplate(writer, "name.gohtml", data)
}


func TestTemplateDataServer(t *testing.T){
	server := http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(TemplateData),
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}

func TestTemplateDataTesting(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	TemplateData(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
}

// dengan struct

type Address struct {
	Street string
}

type Page struct {
	Title string
	Name string
	Address Address
}

func TemplateDataStruct (writer http.ResponseWriter, r *http.Request){
	t := template.Must(template.ParseFiles("./tamplates/name1.gohtml"))


	// masukan banyak data secara dinamis
	t.ExecuteTemplate(writer, "name1.gohtml", Page{
		Title: "Template Data Struct",
		Name: "Maharani",
		Address: Address{
			Street: "Jalan Belum Ada",
		},
	})
}

func TestTemplateDataStructTesting(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	TemplateDataStruct(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
}










