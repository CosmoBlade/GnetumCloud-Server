package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const Port = "8080"
const UploadDir = "./storage"

var AdminToken = generateToken()

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func logAction(msg string) {
	f, _ := os.OpenFile("latest.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()
	entry := fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
	fmt.Print(entry)
	f.WriteString(entry)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем только download, остальное требует токен
		if r.Header.Get("X-Auth-Token") != AdminToken && r.URL.Path != "/download" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		logAction(fmt.Sprintf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr))
		next.ServeHTTP(w, r)
	})
}

func main() {
	os.MkdirAll(UploadDir, 0755)
	mux := http.NewServeMux()

	mux.HandleFunc("/list", listHandler)
	mux.HandleFunc("/upload", uploadHandler)
	mux.HandleFunc("/download/", downloadHandler)
	mux.HandleFunc("/manage", manageHandler)

	fmt.Printf("Starting...\nIP: %s:%s\nToken: %s\n", getPublicIP(), Port, AdminToken)
	http.ListenAndServe(":"+Port, loggingMiddleware(mux))
}

func getPublicIP() string {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "localhost"
	}
	defer resp.Body.Close()
	ip, _ := io.ReadAll(resp.Body)
	return string(ip)
}

func manageHandler(w http.ResponseWriter, r *http.Request) {
	cmd, src, dst := r.URL.Query().Get("cmd"), r.URL.Query().Get("src"), r.URL.Query().Get("dst")
	switch cmd {
	case "mkdir":
		os.MkdirAll(filepath.Join(UploadDir, src), 0755)
	case "delete":
		os.RemoveAll(filepath.Join(UploadDir, src))
	case "rename":
		os.MkdirAll(filepath.Dir(filepath.Join(UploadDir, dst)), 0755)
		os.Rename(filepath.Join(UploadDir, src), filepath.Join(UploadDir, dst))
	}
	w.Write([]byte("OK"))
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	files := []string{}
	filepath.Walk(UploadDir, func(path string, info os.FileInfo, err error) error {
		rel, _ := filepath.Rel(UploadDir, path)
		if rel != "." {
			files = append(files, rel)
		}
		return nil
	})
	json.NewEncoder(w).Encode(files)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	file, header, _ := r.FormFile("file")
	defer file.Close()
	dst, _ := os.Create(filepath.Join(UploadDir, header.Filename))
	defer dst.Close()
	io.Copy(dst, file)
	w.Write([]byte("OK"))
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join(UploadDir, r.URL.Path[len("/download/"):]))
}
