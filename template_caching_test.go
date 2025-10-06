 package web
 
 import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"embed"
)

   
// template caching

type PageRange1 struct {
	Title string
	Hobbies []string
}

//go:embed tamplates/*.gohtml
var templates embed.FS

var myTemplates =  template.Must(template.ParseFS(templates, "tamplates/*.gohtml"))

func TemplateCaching1(w http.ResponseWriter, r *http.Request) {
	myTemplates.ExecuteTemplate(w, "range.gohtml", PageRange1{
    Title:   "Template Operator Range",
    Hobbies: []string{"Coding", "Membaca"},
})

}

func TestTemplateCaching1(t *testing.T) {
			cord := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
			
			
			 TemplateCaching1(cord, req)
			
			response := cord.Result()
			body, _ := io.ReadAll(response.Body)
			fmt.Println(string(body))
		   }

func TemplateCaching2(w http.ResponseWriter, r *http.Request) {
	myTemplates.ExecuteTemplate(w, "simple.gohtml", "Hello html template")
}

func TestTemplateCaching2(t *testing.T) {
			cord := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
			
			
			 TemplateCaching2(cord, req)
			
			response := cord.Result()
			body, _ := io.ReadAll(response.Body)
			fmt.Println(string(body))
		   }
// akhir template caching	  
	  
	  
	  
	  
   
   
   
   
   
   