package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		podName, _ := os.Hostname()
		message := os.Getenv("MESSAGE");
		guest := os.Getenv("GUEST");

		if message == "" || guest == "" {
			message = "env file not loaded";
		}

		fmt.Fprintf(w, "%s\nrunning on pod: %s\nhi %s!", message, podName, guest);
	});

	fmt.Println("server listening on 8080");
	http.ListenAndServe(":8080", nil);
}
