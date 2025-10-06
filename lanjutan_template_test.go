package web

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)


// Perbandingan Operator Template

type PagePerbandingan struct {
	Title string
	Age int8
	Masukan string
}


func TemplateOperatorPerbandingan(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if(err != nil) {
		panic(err)
	}
	ageStr := r.PostForm.Get("age")

	// konversi string → int → int8
	ageInt, err := strconv.Atoi(ageStr)
	if err != nil {
		ageInt = 0
	}

	t := template.Must(template.ParseGlob("./tamplates/*.gohtml"))
	
	t.ExecuteTemplate(w, "comparator.gohtml", PagePerbandingan{
		Title: "Template Operator Perbandingan",
		Age: int8(ageInt),
		Masukan: ageStr,
	})
	
}

 func TestTemplateOperatorPerbandingan(t *testing.T) {
	requestBody := strings.NewReader("age=90")
	
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", requestBody)
	
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	
	recorder := httptest.NewRecorder()
	TemplateOperatorPerbandingan(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
 // Akhir Perbandingan Operator Template
 
 
 
 // Iterasi Range Operator Template
 
 type PageRange struct {
	Title string
	Hobbies  []string
 }
 
 func TemplateOperatorRange(w http.ResponseWriter, r *http.Request) {
	

	t := template.Must(template.ParseGlob("./tamplates/*.gohtml"))
	
	t.ExecuteTemplate(w, "range.gohtml", PageRange{
		Title: "Template Operator Range",
		Hobbies: []string{"Coding", "Membaca"},
		
		//Hobbies: []string{}, ini yang tidak ada data
	})
	
}

 func TestTemplateOperatorRange(t *testing.T) {

	
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	
	recorder := httptest.NewRecorder()
	TemplateOperatorRange(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
 
  // Akhir Iterasi Range Operator Template
 
 
   // With Operator Template
   
   type Alamat struct {
	 Province string
	 City string
   }
   
    type PageWith struct {
		Title string
		Name string
		Address  Alamat
	}
	
	func TemplateOperatorWith(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.ParseGlob("./tamplates/*.gohtml"))
		
		t.ExecuteTemplate(w, "address.gohtml", PageWith{
			Title: "Template Operator With",
			Name: "Maharani Nabila P",
			Address: Alamat{
				Province: "Jawa Tengah",
				City: "Semarang",
			},
		})
	
	}

 func TestTemplateOperatorWith(t *testing.T) {

	
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	
	recorder := httptest.NewRecorder()
	TemplateOperatorWith(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
 func TestTemplateOperatorWithServer(t *testing.T){
	server := http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(TemplateOperatorWith),
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
 
   
   // Akhir With Operator Template
   
   
   // Template Layout Operator Template
   
       type PageLayout struct {
		Title string
		Name string

	}
	
	func TemplateOperatorLayout(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.ParseFiles(
		"./tamplates/header.gohtml",
		"./tamplates/footer.gohtml",
		"./tamplates/layout.gohtml",
		))
		
		t.ExecuteTemplate(w, "layout", PageLayout{
			Title: "Template Operator Layout",
			Name: "Maharani Nabila P",
			
		})
	
	}

 func TestTemplateOperatorLayout(t *testing.T) {

	
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	
	recorder := httptest.NewRecorder()
	TemplateOperatorLayout(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
 
 
 
  type PageLayout1 struct {
		Title string
		Name string
		Header string
		Footer string
	}
	
	func TemplateOperatorLayout1(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.ParseFiles(
		"./tamplates/header1.gohtml",
		"./tamplates/footer1.gohtml",
		"./tamplates/layout1.gohtml",
		))
		
		t.ExecuteTemplate(w, "layout1", PageLayout1{
			Title: "Template Layout Navigasi",
			Name: "Maharani",
			Header: "Header Navigasi",
			Footer: "Footer Navigasi",
			
		})
	
	}
	
	func TemplateOperatorAbout1(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.ParseFiles(
		"./tamplates/header1.gohtml",
		"./tamplates/footer1.gohtml",
		"./tamplates/layout1.gohtml",
		))
		
		t.ExecuteTemplate(w, "layout1", PageLayout1{
			Title: "Template Layout Navigasi",
			Name: "Tentang Maharani",
			Header: "Header Navigasi",
			Footer: "Footer Navigasi",
			
		})
	
	}
	
	func TemplateOperatorContact1(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.ParseFiles(
		"./tamplates/header1.gohtml",
		"./tamplates/footer1.gohtml",
		"./tamplates/layout1.gohtml",
		))
		
		t.ExecuteTemplate(w, "layout1", PageLayout1{
			Title: "Template Layout Navigasi",
			Name: "Contact Maharani",
			Header: "Header Navigasi",
			Footer: "Footer Navigasi",
			
		})
	
	}

 func TestTemplateOperatorLayout1Testing(t *testing.T) {

	
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	
	recorder := httptest.NewRecorder()
	TemplateOperatorLayout1(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
  func TestTemplateOperatorLayout1Server(t *testing.T) {
  
	directory := http.Dir("./resources")
	fileServer := http.FileServer(directory)
	
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	mux.HandleFunc("/", TemplateOperatorLayout1)
	mux.HandleFunc("/about", TemplateOperatorAbout1)
	mux.HandleFunc("/contact", TemplateOperatorContact1)


	
	server := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
	
 }
   
   // Akhir template layout Operator Template
   

 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 