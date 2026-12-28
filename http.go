package favolotto

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/tommyblue/favolotto/web"
)

type HTTPServer struct {
	host  string
	port  int
	store *Store
}

func NewHTTPServer(host string, port int, store *Store) *HTTPServer {
	return &HTTPServer{
		host:  host,
		port:  port,
		store: store,
	}
}

func (s *HTTPServer) Run(ctx context.Context) {
	log.Printf("Starting HTTP server on http://%s:%d", s.host, s.port)

	mux := http.NewServeMux()
	mux.Handle("/api/v1/", s.apiMux())
	mux.Handle("/", web.Handler())

	httpServer := &http.Server{
		Addr:              net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port)),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		// long enough to upload a song over a slow wifi
		ReadTimeout:    300 * time.Second,
		WriteTimeout:   300 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "error listening and serving: %s\n", err)
		}
	}()

	<-ctx.Done()

	if err := httpServer.Shutdown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error shutting down server: %s\n", err)
	}

	log.Println("HTTP server stopped")
}

func (s *HTTPServer) apiMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /songs", s.listSongs)
	mux.HandleFunc("GET /tags", s.tagReads)
	mux.HandleFunc("GET /tags/current", s.currentTag)
	mux.HandleFunc("PUT /song", s.putSong)
	mux.HandleFunc("DELETE /song", s.deleteSong)
	return http.StripPrefix("/api/v1", mux)
}

type tagRequest struct {
	NfcTag string `json:"nfc_tag"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("error encoding response: %v", err)
	}
}

func (s *HTTPServer) listSongs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.store.getMetadata())
}

func (s *HTTPServer) currentTag(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, tagRequest{NfcTag: s.store.LastNfc()})
}

func (s *HTTPServer) tagReads(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.store.TagReads())
}

func (s *HTTPServer) putSong(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(150 << 20) // 150 MB
	file, header, err := r.FormFile("song")
	if err != nil {
		http.Error(w, "Error uploading file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	nfcTag := r.FormValue("nfc_tag")
	if nfcTag == "" {
		http.Error(w, "Missing nfc_tag", http.StatusBadRequest)
		return
	}

	if err := s.store.putSong(nfcTag, header.Filename, file); err != nil {
		http.Error(w, "Error saving file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (s *HTTPServer) deleteSong(w http.ResponseWriter, r *http.Request) {
	var req tagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error decoding request", http.StatusBadRequest)
		return
	}

	if req.NfcTag == "" {
		http.Error(w, "Missing nfc_tag", http.StatusBadRequest)
		return
	}

	if err := s.store.deleteSong(req.NfcTag); err != nil {
		http.Error(w, fmt.Sprintf("Error deleting song: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
