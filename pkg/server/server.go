package server

import "net/http"

func Run(port string) error {
	webDir := "web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	return http.ListenAndServe(":"+port, nil)
}
