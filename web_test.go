package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", r, err)
	}
	var h map[string]any
	json.NewDecoder(r.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara537" {
		t.Fatalf("health inesperado: %v", h)
	}

	r, _ = http.Get(srv.URL + "/")
	body := make([]byte, 65536)
	n, _ := r.Body.Read(body)
	if !strings.Contains(string(body[:n]), "BILHETERIA") && !strings.Contains(string(body[:n]), "Bilheteria") {
		t.Fatal("UI sem bilheteria")
	}

	r, err = http.Post(srv.URL+"/api/maratona", "application/json",
		strings.NewReader(`{"minutos":300,"genero":""}`))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("maratona: %v %v", r, err)
	}
	var m Maratona
	json.NewDecoder(r.Body).Decode(&m)
	if m.Minutos != 300 || len(m.Titulos) != 3 {
		t.Fatalf("maratona via API: %+v", m)
	}

	r, _ = http.Post(srv.URL+"/api/maratona", "application/json", strings.NewReader(`{"minutos":-5}`))
	if r.StatusCode != 400 {
		t.Fatalf("minutos negativos deveriam dar 400, veio %d", r.StatusCode)
	}
}
