package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	servidor := httptest.NewServer(novoHandler())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara553" || health["porta"] != float64(5530) || health["ok"] != true {
		t.Errorf("health inesperado: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	pagina, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(pagina), "CADERNETA DE FIADO") {
		t.Error("página sem a caderneta")
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo struct {
		Resumo Resumo `json:"resumo"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.Resumo.FiadoTotal != 617.50 {
		t.Errorf("demo fiado = %.2f", demo.Resumo.FiadoTotal)
	}

	corpo, _ := json.Marshal(dadosDemo())
	resp, err = http.Post(servidor.URL+"/api/analisar", "application/json",
		strings.NewReader(string(corpo)))
	if err != nil {
		t.Fatal(err)
	}
	var resumo Resumo
	_ = json.NewDecoder(resp.Body).Decode(&resumo)
	resp.Body.Close()
	if len(resumo.Vencidos) != 1 {
		t.Errorf("POST analisar vencidos: %v", resumo.Vencidos)
	}
}
