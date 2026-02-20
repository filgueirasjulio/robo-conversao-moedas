package views

import (
	"fmt"
	"net/http"
)

func RenderView(w http.ResponseWriter, viewName string) {
	switch viewName {
	case "home":
		fmt.Fprintln(w, "tudo ok")
	default:
		fmt.Fprintln(w, "tudo ok")
	}
}