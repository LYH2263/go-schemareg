package api

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/subjects", s.handleListSubjects)
	s.mux.HandleFunc("GET /api/subjects/{name}/versions", s.handleListVersions)
	s.mux.HandleFunc("GET /api/subjects/{name}/versions/{ver}", s.handleGetVersion)
	s.mux.HandleFunc("POST /api/subjects/{name}/versions", s.handleRegister)
	s.mux.HandleFunc("POST /api/subjects/{name}/compat", s.handleCompat)
	s.mux.HandleFunc("GET /", s.handleStatic)
}
