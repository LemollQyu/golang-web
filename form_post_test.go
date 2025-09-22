package web

import ( 
	 "fmt"
	 "net/http" 
	 "testing"
	 "net/http/httptest"
	 "io"
	 "strings"
 )
 
 func FormPost(writer http.ResponseWriter, request *http.Request) {
 
	//parse form dulu
	err := request.ParseForm()
	if(err != nil) {
		panic(err)
	}
	
	name := request.PostForm.Get("name")
	age := request.PostForm.Get("age")
	
	fmt.Fprintf(writer, "Hello nama %s umur %s", name, age )
 }
 
 func TestFormPost(t *testing.T) {
	requestBody := strings.NewReader("name=Maharani&age=20")
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", requestBody)
	
	//wajid post dengan header
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	
	recorder := httptest.NewRecorder()
	FormPost(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
 }
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 
 