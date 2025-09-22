package web

import ( 
	 "fmt"
	 "net/http" 
	 "testing"
	 "net/http/httptest"
	 "io"
	 
 )
 
 
 func RequestHeader(writer http.ResponseWriter, request *http.Request) {

	//header sebenarnya mirip sama query parameter cuma di header itu nggak case sensitif
	contentType := request.Header.Get("content-type")
	fmt.Fprint(writer, contentType)
}

func TestRequestHeader(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", nil)
	request.Header.Add("Content-Type", "application/json")
	
	recorder := httptest.NewRecorder()
	
	RequestHeader(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(string(body))
	
}

func ResponseHeader(writer http.ResponseWriter, request *http.Request) {

	//tambah response headernya
	writer.Header().Add("X-Powered-by", "Lemoll")
	fmt.Fprint(writer, "OK Berhasil")

}

func TestResponseHeader(t *testing.T){
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", nil)
	//tambah header	Content-Type karena post
	request.Header.Add("Content-Type", "application/json")
	
	recorder := httptest.NewRecorder()
	ResponseHeader(recorder, request)
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Printf("body: %s, header : %s\n", string(body),  response.Header.Get("X-Powered-by"))
}





