package main

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// ARA 471 — Vigia de Senhas.
// A senha analisada vive só na memória durante a análise: nunca é gravada
// em disco, nunca vai para log e nunca é ecoada de volta na API. As
// ocorrências citam tipo, posição e tamanho do padrão — jamais o trecho.

const maxRunas = 256

type Classes struct {
	Minusculas int `json:"minusculas"`
	Maiusculas int `json:"maiusculas"`
	Digitos    int `json:"digitos"`
	Simbolos   int `json:"simbolos"`
	Espacos    int `json:"espacos"`
	Outros     int `json:"outros"`
}

type Ocorrencia struct {
	Tipo       string  `json:"tipo"`
	Descricao  string  `json:"descricao"`
	Penalidade float64 `json:"penalidade_bits"`
}

type TempoQuebra struct {
	Cenario          string  `json:"cenario"`
	TentativasPorSeg float64 `json:"tentativas_por_segundo"`
	Tempo            string  `json:"tempo"`
	SegundosLog10    float64 `json:"segundos_log10"`
}

type Analise struct {
	Comprimento      int           `json:"comprimento"`
	Classes          Classes       `json:"classes"`
	TamanhoConjunto  int           `json:"tamanho_conjunto"`
	EntropiaBruta    float64       `json:"entropia_bruta_bits"`
	Penalidades      float64       `json:"penalidades_bits"`
	EntropiaEfetiva  float64       `json:"entropia_efetiva_bits"`
	Nota             int           `json:"nota"`
	Classificacao    string        `json:"classificacao"`
	Ocorrencias      []Ocorrencia  `json:"ocorrencias"`
	Sugestoes        []string      `json:"sugestoes"`
	TemposQuebra     []TempoQuebra `json:"tempos_quebra"`
	AvisoPrivacidade string        `json:"aviso_privacidade"`
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }

// analisar é o coração do vigia. Não guarda nada: recebe, mede, esquece.
func analisar(senha string) (Analise, error) {
	runas := []rune(senha)
	if len(runas) == 0 {
		return Analise{}, fmt.Errorf("senha vazia: nada para rondar")
	}
	if len(runas) > maxRunas {
		return Analise{}, fmt.Errorf("senha longa demais: máximo de %d caracteres", maxRunas)
	}

	var cl Classes
	for _, r := range runas {
		switch {
		case unicode.IsLower(r):
			cl.Minusculas++
		case unicode.IsUpper(r):
			cl.Maiusculas++
		case unicode.IsDigit(r):
			cl.Digitos++
		case r == ' ':
			cl.Espacos++
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			cl.Simbolos++
		default:
			cl.Outros++
		}
	}

	// Tamanho do conjunto de caracteres que a senha usa (pool).
	pool := 0
	if cl.Minusculas > 0 {
		pool += 26
	}
	if cl.Maiusculas > 0 {
		pool += 26
	}
	if cl.Digitos > 0 {
		pool += 10
	}
	if cl.Simbolos > 0 {
		pool += 32 // pontuação ASCII
	}
	if cl.Espacos > 0 {
		pool += 1
	}
	if cl.Outros > 0 {
		pool += 50 // letras acentuadas e demais sinais Unicode (aproximação)
	}

	bruta := float64(len(runas)) * math.Log2(float64(pool))

	ocorrencias, penalidade, teto := detectarPadroes(senha, runas, cl, bruta)

	efetiva := bruta - penalidade
	if teto >= 0 && efetiva > teto {
		// Senha comum inteira: não importa o pool, ela está nas listas
		// que todo atacante testa primeiro.
		penalidade += efetiva - teto
		efetiva = teto
	}
	if efetiva < 0 {
		penalidade += efetiva
		efetiva = 0
	}

	nota := notaDe(efetiva)
	a := Analise{
		Comprimento:      len(runas),
		Classes:          cl,
		TamanhoConjunto:  pool,
		EntropiaBruta:    arred1(bruta),
		Penalidades:      arred1(penalidade),
		EntropiaEfetiva:  arred1(efetiva),
		Nota:             nota,
		Classificacao:    classificacaoDe(efetiva),
		Ocorrencias:      ocorrencias,
		Sugestoes:        sugestoesDe(runas, cl, ocorrencias, efetiva),
		TemposQuebra:     temposDeQuebra(efetiva),
		AvisoPrivacidade: "A senha foi analisada só na memória desta máquina: não foi gravada, registrada em log nem devolvida nesta resposta.",
	}
	if a.Ocorrencias == nil {
		a.Ocorrencias = []Ocorrencia{}
	}
	return a, nil
}

// notaDe mapeia bits efetivos para 0–100 por interpolação entre marcos.
func notaDe(bits float64) int {
	marcos := []struct{ bits, nota float64 }{
		{0, 0}, {28, 25}, {50, 50}, {75, 75}, {100, 90}, {128, 100},
	}
	if bits >= 128 {
		return 100
	}
	for i := 1; i < len(marcos); i++ {
		if bits <= marcos[i].bits {
			a, b := marcos[i-1], marcos[i]
			n := a.nota + (bits-a.bits)/(b.bits-a.bits)*(b.nota-a.nota)
			return int(math.Round(n))
		}
	}
	return 100
}

func classificacaoDe(bits float64) string {
	switch {
	case bits < 28:
		return "Muito fraca"
	case bits < 50:
		return "Fraca"
	case bits < 75:
		return "Razoável"
	case bits < 100:
		return "Forte"
	default:
		return "Excelente"
	}
}

var cenarios = []struct {
	nome string
	taxa float64
}{
	{"Online, com limite de tentativas", 10},
	{"Offline, hash forte (bcrypt/argon2)", 10000},
	{"Offline, GPU rápida (hash fraco)", 1e10},
}

// temposDeQuebra estima o tempo médio: metade do espaço de busca,
// 2^(bits-1) tentativas, em cada cenário. Trabalha em log10 para
// senhas fortes não estourarem float64.
func temposDeQuebra(bits float64) []TempoQuebra {
	out := make([]TempoQuebra, 0, len(cenarios))
	for _, c := range cenarios {
		log10Seg := (bits-1)*math.Log10(2) - math.Log10(c.taxa)
		if bits <= 1 {
			log10Seg = -math.Log10(c.taxa)
		}
		out = append(out, TempoQuebra{
			Cenario:          c.nome,
			TentativasPorSeg: c.taxa,
			Tempo:            formatarDuracao(log10Seg),
			SegundosLog10:    math.Round(log10Seg*100) / 100,
		})
	}
	return out
}

func formatarDuracao(log10Seg float64) string {
	if log10Seg < 0 {
		return "instantâneo"
	}
	seg := math.Pow(10, log10Seg)
	unidades := []struct {
		limite float64 // em segundos
		div    float64
		um     string
		muitos string
	}{
		{60, 1, "segundo", "segundos"},
		{3600, 60, "minuto", "minutos"},
		{86400, 3600, "hora", "horas"},
		{86400 * 365.25, 86400, "dia", "dias"},
		{86400 * 365.25 * 1000, 86400 * 365.25, "ano", "anos"},
		{86400 * 365.25 * 1e6, 86400 * 365.25 * 1000, "mil anos", "mil anos"},
		{86400 * 365.25 * 1e9, 86400 * 365.25 * 1e6, "milhão de anos", "milhões de anos"},
	}
	for _, u := range unidades {
		if seg < u.limite {
			v := seg / u.div
			if v < 1.5 {
				return "cerca de 1 " + u.um
			}
			return fmt.Sprintf("cerca de %s %s", numeroPT(v), u.muitos)
		}
	}
	anosLog10 := log10Seg - math.Log10(86400*365.25)
	if anosLog10 > 10.14 { // idade do universo ≈ 1,38×10^10 anos
		return fmt.Sprintf("cerca de 10^%d anos — muito além da idade do universo", int(math.Round(anosLog10)))
	}
	return fmt.Sprintf("cerca de %s bilhões de anos", numeroPT(seg/(86400*365.25*1e9)))
}

// numeroPT formata com vírgula decimal e ponto de milhar, sem casas
// desnecessárias.
func numeroPT(v float64) string {
	if v >= 100 {
		s := fmt.Sprintf("%.0f", v)
		var partes []string
		for len(s) > 3 {
			partes = append([]string{s[len(s)-3:]}, partes...)
			s = s[:len(s)-3]
		}
		partes = append([]string{s}, partes...)
		return strings.Join(partes, ".")
	}
	if v >= 10 {
		return strings.Replace(fmt.Sprintf("%.0f", v), ".", ",", 1)
	}
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}

func sugestoesDe(runas []rune, cl Classes, oc []Ocorrencia, efetiva float64) []string {
	tipos := map[string]bool{}
	for _, o := range oc {
		tipos[o.Tipo] = true
	}
	var s []string
	if len(runas) < 14 {
		s = append(s, "Alongue: 14+ caracteres, ou uma frase-senha de 4 a 6 palavras sem relação entre si, valem mais que símbolos forçados.")
	}
	if tipos["palavra-comum"] || tipos["senha-comum"] {
		s = append(s, "Troque a palavra conhecida: listas de ataque em português testam essas palavras — e as trocas óbvias de letra por número — logo no começo.")
	}
	if tipos["data"] || tipos["ano"] {
		s = append(s, "Tire datas e anos: aniversários e anos correntes são dos primeiros palpites de qualquer ronda de ataque.")
	}
	if tipos["sequencia"] || tipos["teclado"] || tipos["repeticao"] {
		s = append(s, "Quebre o desenho previsível: sequências, fileiras do teclado e repetições encurtam muito a busca do atacante.")
	}
	classes := 0
	for _, n := range []int{cl.Minusculas, cl.Maiusculas, cl.Digitos, cl.Simbolos} {
		if n > 0 {
			classes++
		}
	}
	if classes < 3 && len(runas) < 20 {
		s = append(s, "Misture classes (minúsculas, maiúsculas, dígitos, símbolos) ou compense com muito mais comprimento.")
	}
	if efetiva >= 75 && len(s) == 0 {
		s = append(s, "A ronda está tranquila: mantenha esta senha única para este serviço e guarde-a num gerenciador de senhas.")
	}
	s = append(s, "Use uma senha diferente em cada serviço e ative a verificação em duas etapas onde houver.")
	return s
}
