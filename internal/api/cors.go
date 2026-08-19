package api

import "net/http"

// applyCORS 写入 CORS 头。
func applyCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
}

// isPreflight 是否预检。
func isPreflight(r *http.Request) bool {
	return r != nil && r.Method == http.MethodOptions
}
