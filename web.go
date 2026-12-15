package main

// Servidor local do ARA 553 — só 127.0.0.1, só stdlib.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 5530

func escreverJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(valor)
}

func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara553", "porta": portaPadrao, "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		dados := dadosDemo()
		resumo, err := analisar(dados)
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"dados": dados, "resumo": resumo})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 1_000_000))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		mercado := dadosDemo()
		if len(corpo) > 0 && string(corpo) != "{}" {
			if err := json.Unmarshal(corpo, &mercado); err != nil {
				escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
				return
			}
		}
		resumo, err := analisar(mercado)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resumo)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 553 Mercados de Bairro em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoHandler())
}
