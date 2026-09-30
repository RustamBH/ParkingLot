// Package web отдаёт встроенный в бинарник фронтенд.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var staticFiles embed.FS

// RegisterRoutes регистрирует фронтенд по адресу /ui/ (запрос /ui ServeMux сам перенаправит на /ui/)
func RegisterRoutes(mux *http.ServeMux) {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err) // каталог встроен при компиляции, ошибка невозможна
	}
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", http.FileServerFS(static)))
}
