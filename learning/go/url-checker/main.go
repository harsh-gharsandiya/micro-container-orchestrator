package main

import (
	"fmt"
	"net/http"
)


func checkURL(url string, ch chan string) {
	resp, err := http.Get(url)

	if err != nil {
		ch <- url + " is Down"
		return
	}
	defer resp.Body.Close()

	ch <- url + " is Up"
}

func main() {
	urls := []string {
		"https://google.com",
		"https://github.com",
		"http://aaljlja.ao/",
	}

	ch := make(chan string)

	for _, url := range urls {
		go checkURL(url, ch)
	}

	for i := 0; i<len(urls); i++ {
		fmt.Println(<- ch)
	}

}