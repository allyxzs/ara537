package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara537", "porta": 5370})
	})
	mux.HandleFunc("/api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		ts := catalogoDemo()
		escreverJSON(w, map[string]any{
			"titulos": ts, "estatisticas": estatisticas(ts), "recomendacoes": recomendar(ts),
		})
	})
	mux.HandleFunc("/api/maratona", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Minutos int    `json:"minutos"`
			Genero  string `json:"genero"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Minutos < 0 || req.Minutos > 100000 {
			http.Error(w, `{"erro":"minutos inválidos"}`, http.StatusBadRequest)
			return
		}
		escreverJSON(w, maratona(catalogoDemo(), req.Minutos, req.Genero))
	})
	return mux
}

func servir() error {
	fmt.Println("ARA 537 Cinema em http://127.0.0.1:5370 (só localhost, Ctrl+C para sair)")
	return http.ListenAndServe("127.0.0.1:5370", novoMux())
}
