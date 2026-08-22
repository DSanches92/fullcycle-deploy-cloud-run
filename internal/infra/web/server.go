package web

import (
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	addr string
	mux  *http.ServeMux
}

func NewServer(addr string, mux *http.ServeMux) *Server {
	return &Server{
		addr: addr,
		mux:  mux,
	}
}

func (s *Server) Start() {
	fmt.Printf("Server starting on port %s\n", s.addr)
	log.Fatal(http.ListenAndServe(s.addr, s.mux))
}
