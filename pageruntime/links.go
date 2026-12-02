package pageruntime

import (
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// serveLink serves GET /links/{id}/{path...}: a file of a linked runtime's
// checkout, the "server" transport the page-runtime link host reads library
// source and link manifests from. os.Root rejects paths and symlinks that
// escape the checkout.
func (h *Host) serveLink(w http.ResponseWriter, r *http.Request) {
	link, ok := h.Cache.Pinned.Link(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	name := r.PathValue("path")
	if !fs.ValidPath(name) || strings.Contains(name, `\`) {
		http.Error(w, "invalid link path", http.StatusBadRequest)
		return
	}
	dir, err := os.OpenRoot(link.Checkout)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer dir.Close()
	file, err := dir.Open(name)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		respond(w, nil, err)
		return
	}
	if info.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}
