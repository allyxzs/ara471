package main

import (
	"fmt"
	"strings"
)

// Senhas fictícias da demo — inventadas para a ronda de exemplo, nunca
// foram de ninguém. A demo é determinística: mesmos valores em qualquer
// máquina, clone ou checkout (nada de relógio, git ou rede).
type exemploDemo struct {
	rotulo string
	senha  string
}

var exemplosDemo = []exemploDemo{
	{"comum + sequência", "senha123"},
	{"palavra + ano", "Futebol2024!"},
	{"fileira do teclado", "qwertyuiop"},
	{"data de aniversário", "01011990"},
	{"repetição", "aaaaaaaaaaaa"},
	{"palavra disfarçada", "Tr0p1cal!Manga#47"},
	{"frase-senha", "cavalo-bateria-grampo-rio-azul-nuvem-9"},
	{"aleatória forte", "Xk9#mQ2$vL8!pR4&zN7"},
}

func rodarDemo() string {
	var b strings.Builder
	b.WriteString("ARA 471 — Vigia de Senhas · ronda de demonstração\n")
	b.WriteString("Senhas fictícias, análise 100% local: nada é gravado nem transmitido.\n\n")
	for i, ex := range exemplosDemo {
		a, err := analisar(ex.senha)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "[%d] %s — %q (fictícia)\n", i+1, ex.rotulo, ex.senha)
		fmt.Fprintf(&b, "    nota %d/100 · %s · %.1f bits efetivos (brutos %.1f, penalidades %.1f)\n",
			a.Nota, a.Classificacao, a.EntropiaEfetiva, a.EntropiaBruta, a.Penalidades)
		fmt.Fprintf(&b, "    comprimento %d · conjunto de %d caracteres · GPU rápida: %s\n",
			a.Comprimento, a.TamanhoConjunto, a.TemposQuebra[2].Tempo)
		if len(a.Ocorrencias) == 0 {
			b.WriteString("    ocorrências: nenhuma — ronda tranquila\n")
		} else {
			tipos := make([]string, 0, len(a.Ocorrencias))
			for _, o := range a.Ocorrencias {
				tipos = append(tipos, o.Tipo)
			}
			fmt.Fprintf(&b, "    ocorrências: %s\n", strings.Join(tipos, ", "))
		}
	}
	b.WriteString("\nResumo da ronda: comprimento e imprevisibilidade vencem símbolos forçados;\n")
	b.WriteString("palavra conhecida + ano continua fraca mesmo com maiúscula e exclamação.\n")
	return b.String()
}
