package server

import (
	"net/http"

	"github.com/AndreiBerezin/pixoo64/pkg/log"
)

type Handler interface {
	SetOnAir(on bool)
	SetDoorbell(on bool, camera string)
}

type Server struct {
	address string
	handler Handler
}

func New(addr string, handler Handler) *Server {
	if addr == "" {
		addr = ":8080"
	}
	return &Server{address: addr, handler: handler}
}

func (s *Server) Start() {
	log.Info("http server listening on " + s.address)
	if err := http.ListenAndServe(s.address, s.routes()); err != nil {
		log.Fatal("http server error: " + err.Error())
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mic/on", func(w http.ResponseWriter, r *http.Request) {
		s.handler.SetOnAir(true)
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /mic/off", func(w http.ResponseWriter, r *http.Request) {
		s.handler.SetOnAir(false)
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("POST /doorbell/on", func(w http.ResponseWriter, r *http.Request) {
		camera := r.URL.Query().Get("camera")
		if camera == "" {
			http.Error(w, "camera query param is required", http.StatusBadRequest)
			return
		}
		s.handler.SetDoorbell(true, camera)
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /doorbell/off", func(w http.ResponseWriter, r *http.Request) {
		s.handler.SetDoorbell(false, "")
		w.WriteHeader(http.StatusOK)
	})

	return mux
}
