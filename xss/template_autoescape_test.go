package xss

import (
    "net/http"
	"io"
	"testing"
	"net/http/httptest"
	"fmt"
    "web"
)

type Qwe struct {
    Title string
    Body  string
}

func TemplateAutoEscape(w http.ResponseWriter, r *http.Request) {
    web.MyTemplates.ExecuteTemplate(w, "post.gohtml", Qwe{
        Title: "Template Auto Escape",
        Body:  "<p>ini body</p>",
    })
}


func TestTemplateAutoEscape(t *testing.T) {
			cord := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
			
			
			 TemplateAutoEscape(cord, req)
			
			response := cord.Result()
			body, _ := io.ReadAll(response.Body)
			fmt.Println(string(body))
		   }
		   
		   
		   
		   
		   
		   
		   
		   