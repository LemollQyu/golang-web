package web

import (
	"fmt"
	"net/http"
	"testing"
	"net/http/httptest"
	"io"
)

func SetCookie(writer http.ResponseWriter, request *http.Request){

	//buat cookie
	
	cookie := new(http.Cookie)
	cookie.Name = "Lemoll"
	cookie.Value = request.URL.Query().Get("kuki")
	
	//set pathnya ini unutk aktifnya di url mana
	// defaultnya akan ter set di url di handler itu, misal bikinnya di login, maka aktifnya di login, tapi kalo set path "/" maka akan aktif disemuanya
	
	cookie.Path = "/"
	
	http.SetCookie(writer, cookie)
	fmt.Fprint(writer, "cookie berhasi dibuat")
}

func GetCookie(writer http.ResponseWriter, request *http.Request){
	
	//ambil cookie
	cookie, err := request.Cookie("Lemoll")
	if err != nil {
		fmt.Fprint(writer, "tidak ada cookie")
	} else {
		fmt.Fprintf(writer, "Cookie : %s", cookie.Value)
	}
}

func TestHandlerCookie(t *testing.T) {

	mux := http.NewServeMux()
	mux.HandleFunc("/set-cookie", SetCookie)
	mux.HandleFunc("/get-cookie", GetCookie)
	
	

	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}

func TestCookie(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/set-cookie?kuki=maharani", nil)
    recorder := httptest.NewRecorder()

    SetCookie(recorder, request)

    response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
    fmt.Println(string(body))
	
	//ambil cookienya
	cookies := recorder.Result().Cookies()
	kuki := cookies[0]
	fmt.Println(kuki.Value)
	
	for _, cookie := range cookies {
		fmt.Printf("%s : %s\n", cookie.Name, cookie.Value)
	}
}











