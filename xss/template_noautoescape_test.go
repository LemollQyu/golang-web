package xss

import (
    "net/http"
	"io"
	"testing"
	"net/http/httptest"
	"fmt"
    "web"
	"html/template"

)

type Qye struct {
    Title string
    Body  template.HTML
}

func TemplateNoAutoEscape(w http.ResponseWriter, r *http.Request) {
    web.MyTemplates.ExecuteTemplate(w, "post.gohtml", Qye{
        Title: "Template Auto Escape",
        Body:  template.HTML("<p>ini body</p>"),
    })
}


func TestTemplateNoAutoEscape(t *testing.T) {
			cord := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
			
			
			 TemplateNoAutoEscape(cord, req)
			
			response := cord.Result()
			body, _ := io.ReadAll(response.Body)
			fmt.Println(string(body))
		   }
		   
		   
		   
		   
		   
		   
		   
		   