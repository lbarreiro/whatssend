package web

import (
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/skip2/go-qrcode"

	"whatssend/internal/whatsapp"
)

type Server struct {
	mux  *http.ServeMux
	tmpl *template.Template
	wa   *whatsapp.Client
}

func New(wa *whatsapp.Client) *Server {
	mux := http.NewServeMux()

	s := &Server{
		mux:  mux,
		tmpl: template.Must(template.ParseFiles("web/templates/index.html")),
		wa:   wa,
	}

	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/qr", s.qr)
	mux.HandleFunc("/reset", s.reset)
	mux.HandleFunc("/api/send", s.send)

	return s
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	_ = s.tmpl.Execute(w, whatsapp.CurrentState)
}

func (s *Server) qr(w http.ResponseWriter, r *http.Request) {
	if whatsapp.CurrentState.QR == "" {
		http.NotFound(w, r)
		return
	}

	png, err := qrcode.Encode(whatsapp.CurrentState.QR, qrcode.Medium, 300)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}

func (s *Server) reset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := s.wa.ResetSession(); err != nil {
		http.Error(w, "failed to reset WhatsApp session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

type sendRequest struct {
	To      string `json:"to"`
	Message string `json:"message"`
}

func (s *Server) send(w http.ResponseWriter, r *http.Request) {
	var req sendRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.To == "" {
		http.Error(w, "missing field: to", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		http.Error(w, "missing field: message", http.StatusBadRequest)
		return
	}

	err := s.wa.SendText(req.To, req.Message)

	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
	})
}
