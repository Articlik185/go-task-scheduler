package server

import (
	"net/http"

	"github.com/Articlik185/go-task-scheduler/pkg/api"
)

func Run(port string) error {
	webDir := "web"

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	return http.ListenAndServe(":"+port, nil)
}
