package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"strings"
	"io"
)

func handlerResponseCode(writer http.ResponseWriter, request *http.Request){
	err := request.ParseForm()
	if (err != nil ) {
		panic(err)
	}
	name := request.PostForm.Get("name")
	if name == "" {
		writer.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(writer, "name is empty")
	} else {
		fmt.Fprintf(writer, "Hello %s", name)
	}
}

func TestResponseCode(t *testing.T) {
	requestBody := strings.NewReader("name=maharani")
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080", requestBody)
	
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	
	recorder := httptest.NewRecorder()
	handlerResponseCode(recorder, request)
	
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	fmt.Printf("body : %s, code : %d, statusCode : %s", string(body), response.StatusCode, response.Status)
}
