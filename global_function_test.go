 package web
 
 import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"strings"
)

   
   // template function
   
   type MyHome struct {
	Name string
   }
   
   
   func (myPage MyHome) SayHello(name string) string {
	return "Hello " + name + ", My name is " + myPage.Name
   }
   
   func TemplateGlobalFunction(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.New("FUNCTION").Parse(`{{ len .Name }}`))
	
	t.ExecuteTemplate(w, "FUNCTION", MyPage{
	Name: "Putri",
   })
   }
   
   
   
 
   
   func TestTemplateGlobalFunctionTesting(t *testing.T) {
	cord := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	TemplateGlobalFunction(cord, req)
	
	response := cord.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
   }
   
   
   // Akhir template global function
   
   // Menambahkan global function
   
   type Qi struct {
	  Name string
	  Terus string
	}
   
   func TemplateFunctionMap1(w http.ResponseWriter, r *http.Request) {
  
		fungsi := template.FuncMap{
			"upper": strings.ToUpper,
		}

		// pasang ke template
		tpl := `{{upper .Name}} says: Go!`
		t := template.Must(template.New("demo").Funcs(fungsi).Parse(tpl))
		
		t.ExecuteTemplate(w, "demo", Qi{
			Name : "Annas",
		})
	 
   }
   
   func TemplateFunctionMap2(w http.ResponseWriter, r *http.Request) {
  
		fungsi := template.FuncMap{
			"upper": strings.ToUpper,
			"gupper": func ( s string, n int ) string {
						result := ""
						for i := 0 ; i < n; i++ {
							result += s
						}
						
						return result
					},
		}

		// pasang ke template
		tpl := `{{upper .Name}} says: {{ gupper .Terus 3  }}!`
		t := template.Must(template.New("demo").Funcs(fungsi).Parse(tpl))
		
		t.ExecuteTemplate(w, "demo", Qi{
			Name : "Annas",
			Terus : "Ayo ",
		})
	 
   }
   
    func TestTemplateFunctionMap(t *testing.T) {
	cord := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	
	// TemplateFunctionMap1(cord, req)
	
	 TemplateFunctionMap2(cord, req)
	
	response := cord.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
   }
   
   
      // akhir Menambahkan global function
	  
	  // Function Pipeline
	  // hasil dari function itu dikirim ke function berikutnya
	  
	  type Qre struct {
		Name string
	  }
	  
	   func TemplateFunctionPipeline(w http.ResponseWriter, r *http.Request) {
  
			fungsi := template.FuncMap{
				"upper": func(s string) string {
				  return strings.ToUpper(s)
				},
				"repeat": func(s string) string {
					return " Hello " + s + s
				},
			}
				

			// pasang ke template
			tpl := `{{ .Name | upper  | repeat }}`
			t := template.Must(template.New("demo").Funcs(fungsi).Parse(tpl))
			
			t.ExecuteTemplate(w, "demo", Qre{
				Name : "Go",
			})
			
			// diatas itu pertama akan ubah hurufnya jadi besar baru fungsi dua data dari yang fungsi tadi di cetak 
	 
		}
		
		func TestTemplateFunctionPipeline(t *testing.T) {
			cord := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
			
			
			 TemplateFunctionPipeline(cord, req)
			
			response := cord.Result()
			body, _ := io.ReadAll(response.Body)
			fmt.Println(string(body))
		   }
	  
	  
	  // akhir function pipiline
	  
	  
	  
	  
	  
	  
	  
   
   
   
   
   
   