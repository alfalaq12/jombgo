package kyai

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// LoggerMiddleware writes logs to stdout and to file.
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		msg := fmt.Sprintf("%s | %s %s\n", time.Now().Format(time.RFC3339), r.Method, r.URL.Path)
		fmt.Print(msg)
		appendLog(msg)
		next.ServeHTTP(w, r)
	})
}

func appendLog(msg string) {
	f, err := os.OpenFile("arsip_bupati.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		// cannot open log file — print on stdout only
		fmt.Println("⚠️  Gagal buka arsip_bupati.log:", err)
		return
	}
	defer f.Close()
	f.WriteString(msg)
}
