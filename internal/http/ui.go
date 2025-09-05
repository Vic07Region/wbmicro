package http

import (
	"embed"
	"net/http"
)

//go:embed web/index.html
var webFS embed.FS

func UIHandler() http.Handler {
	fsys := http.FS(webFS)
	fileServer := http.FileServer(fsys)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			data, err := webFS.ReadFile("web/index.html")
			if err != nil {
				http.Error(w, "file not found", http.StatusNotFound)
				return
			}
			_, err = w.Write(data)
			if err != nil {
				return
			}
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
