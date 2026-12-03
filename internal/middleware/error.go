package middleware

import (
	"github.com/igolaizola/goilerplate/internal/api"
	"github.com/igolaizola/goilerplate/internal/ui/components/toast"
	"github.com/igolaizola/goilerplate/internal/ui/pages"
	"github.com/starfederation/datastar-go/datastar"
	"log/slog"
	"net/http"
)

func renderMiddlewareError(w http.ResponseWriter, r *http.Request, status int, title, description string) {
	if isAPIRequest(r) {
		api.Error(w, status, api.CodeForStatus(status), description)
		return
	}
	if r.Header.Get("Datastar-Request") == "true" {
		if err := datastar.NewSSE(w, r).PatchElementTempl(
			toast.Toast(toast.Props{Title: title, Description: description, Type: toast.TypeError}),
			datastar.WithSelector("#toast-container"),
			datastar.WithModeAppend(),
		); err != nil {
			slog.Error("render middleware error toast failed", "error", err)
		}
		return
	}
	w.WriteHeader(status)
	if err := pages.ErrorPage(status, title, description).Render(r.Context(), w); err != nil {
		slog.Error("render middleware error page failed", "error", err)
	}
}
