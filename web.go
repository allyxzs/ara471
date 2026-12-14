package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Servidor da guarita: escuta SÓ em 127.0.0.1, não registra requisições
// (log de acesso poderia capturar corpo/URL) e responde sempre com
// Cache-Control: no-store. A senha do POST /api/analisar é analisada em
// memória e descartada; a resposta não a contém.

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/saude", apiSaude)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/analisar", apiAnalisar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 471 — guarita acesa em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga a lanterna)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta guarita")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiSaude(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"agente":  "ARA 471 — Vigia de Senhas",
		"versao":  versao,
		"local":   true,
		"privado": "a senha analisada nunca é gravada, registrada em log nem devolvida",
	})
}

type itemDemo struct {
	Rotulo        string  `json:"rotulo"`
	SenhaFicticia string  `json:"senha_ficticia"`
	Analise       Analise `json:"analise"`
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	itens := make([]itemDemo, 0, len(exemplosDemo))
	for _, ex := range exemplosDemo {
		a, err := analisar(ex.senha)
		if err != nil {
			continue
		}
		itens = append(itens, itemDemo{Rotulo: ex.rotulo, SenhaFicticia: ex.senha, Analise: a})
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"aviso": "senhas fictícias de demonstração; a sua nunca é devolvida assim",
		"itens": itens,
	})
}

func apiAnalisar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		erroJSON(w, http.StatusMethodNotAllowed, "use POST com JSON {\"senha\": \"...\"}")
		return
	}
	// Corpo pequeno de propósito: senha não é documento.
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var corpo struct {
		Senha *string `json:"senha"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpo); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: esperado {\"senha\": \"...\"}")
		return
	}
	if corpo.Senha == nil {
		erroJSON(w, http.StatusBadRequest, "campo \"senha\" ausente")
		return
	}
	a, err := analisar(*corpo.Senha)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	// a não contém a senha: ocorrências citam tipo/posição/tamanho.
	escreverJSON(w, http.StatusOK, a)
}
