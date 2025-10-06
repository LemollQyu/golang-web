 package web
 
 import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

   
   // template function
   
   type MyPage struct {
	Name string
   }
   
   
   func (myPage MyPage) SayHello(name string) string {
	return "Hello " + name + ", My name is " + myPage.Name
   }
   
   func TemplateFunction(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.New("FUNCTION").Parse(`{{ .SayHello "Maharani" }}`))
	
	t.ExecuteTemplate(w, "FUNCTION", MyPage{
	Name: "Putri",
   })
   }
   
   
   
 
   
   func TestTemplateFunctionTesting(t *testing.T) {
	cord := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	TemplateFunction(cord, req)
	
	response := cord.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
   }
   
   
   // Akhir template function