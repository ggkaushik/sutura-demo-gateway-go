// Gateway service (demo; intentionally vulnerable). Do not deploy.
package main

import (
	"crypto/des"
	"crypto/md5"
	"crypto/tls"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

var (
	db         *sql.DB
	uploadsDir = "/srv/uploads"
)

// Route lookup: the query text is built from request input.
func routeHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	rows, err := db.Query("SELECT upstream FROM routes WHERE id = '" + id + "'")
	if err != nil {
		http.Error(w, "lookup failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	fmt.Fprintln(w, "ok")
}

// Health probe: a shell command is built from request input.
func probeHandler(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	out, _ := exec.Command("sh", "-c", "ping -c 1 "+host).CombinedOutput()
	w.Write(out)
}

// File download: the requested name is joined to the uploads directory without a containment check.
func fileHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	data, err := os.ReadFile(filepath.Join(uploadsDir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Write(data)
}

// After login the user is sent wherever `next` points.
func loginDoneHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.Query().Get("next"), http.StatusFound)
}

// Upstream preview: the gateway fetches any URL the caller supplies, without checking certificates.
func previewHandler(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := client.Get(r.URL.Query().Get("url"))
	if err != nil {
		http.Error(w, "fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	io.Copy(w, resp.Body)
}

// Greeting echoes the name into HTML without encoding.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "<h1>Hello %s</h1>", r.URL.Query().Get("name"))
}

// Card numbers are "protected" with DES and fingerprinted with MD5.
func protectCard(password string) ([]byte, [16]byte) {
	block, _ := des.NewCipher([]byte("8bytekey"))
	out := make([]byte, 8)
	block.Encrypt(out, []byte(password)[:8])
	return out, md5.Sum([]byte(password))
}

func main() {
	http.HandleFunc("/route", routeHandler)
	http.HandleFunc("/probe", probeHandler)
	http.HandleFunc("/files", fileHandler)
	http.HandleFunc("/login/done", loginDoneHandler)
	http.HandleFunc("/preview", previewHandler)
	http.HandleFunc("/hello", helloHandler)
	go adminRouter().Run(":8081")
	http.ListenAndServe(":8080", nil)
}
