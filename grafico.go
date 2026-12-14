package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha, de forma determinística, a entropia efetiva das
// senhas fictícias da demo como barras de luz de lanterna sobre a noite.
// Os rótulos são descritivos — o gráfico não precisa expor senha alguma,
// nem mesmo as fictícias.
func graficoSVG() string {
	const (
		largura  = 820
		altura   = 460
		margemE  = 210
		margemD  = 90
		topo     = 86
		linhaAlt = 40
	)
	util := float64(largura - margemE - margemD)
	maxBits := 0.0
	type linha struct {
		rotulo string
		bits   float64
		nota   int
		classe string
	}
	var linhas []linha
	for _, ex := range exemplosDemo {
		a, err := analisar(ex.senha)
		if err != nil {
			continue
		}
		if a.EntropiaEfetiva > maxBits {
			maxBits = a.EntropiaEfetiva
		}
		linhas = append(linhas, linha{ex.rotulo, a.EntropiaEfetiva, a.Nota, a.Classificacao})
	}
	// Escala com teto visual em 140 bits: acima disso a barra enche e o
	// número ao lado conta a história (frase-senha longa estoura a régua).
	escala := 140.0 // régua fixa: barras comparáveis entre versões
	_ = maxBits

	cor := func(bits float64) string {
		switch {
		case bits < 28:
			return "#e4572e"
		case bits < 50:
			return "#f2a03d"
		case bits < 75:
			return "#ffd166"
		case bits < 100:
			return "#9bc53d"
		default:
			return "#5bc0a7"
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Entropia efetiva das senhas fictícias da demo">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#101a2e"/>` + "\n")
	// Estrelas fixas (posições determinísticas).
	estrelas := [][2]int{{40, 30}, {120, 58}, {700, 36}, {770, 80}, {640, 22}, {300, 26}, {470, 44}, {60, 120}, {790, 150}, {180, 18}}
	for _, e := range estrelas {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="1.6" fill="#cfe3ff" opacity="0.8"/>`+"\n", e[0], e[1])
	}
	b.WriteString(`<circle cx="756" cy="52" r="22" fill="#f4ead2"/><circle cx="747" cy="46" r="19" fill="#101a2e"/>` + "\n")
	b.WriteString(`<text x="36" y="44" font-family="Georgia, serif" font-size="25" fill="#f4ead2">ARA 471 · Vigia de Senhas</text>` + "\n")
	b.WriteString(`<text x="36" y="68" font-family="Georgia, serif" font-size="14" fill="#9fb4d8">Entropia efetiva (bits) das senhas fictícias da ronda de demonstração</text>` + "\n")

	// Régua de marcos: 28 / 50 / 75 / 100 bits.
	for _, marco := range []float64{28, 50, 75, 100} {
		x := float64(margemE) + marco/escala*util
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#33456b" stroke-dasharray="3 4"/>`+"\n",
			x, topo-8, x, topo+len(linhas)*linhaAlt)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#9fb4d8" text-anchor="middle">%.0f</text>`+"\n",
			x, topo+len(linhas)*linhaAlt+18, marco)
	}
	for i, l := range linhas {
		y := topo + i*linhaAlt
		larg := l.bits / escala * util
		if larg > util {
			larg = util
		}
		if larg < 3 {
			larg = 3
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia, serif" font-size="14" fill="#e8eefb" text-anchor="end">%s</text>`+"\n",
			margemE-12, y+17, escaparXML(l.rotulo))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="22" rx="4" fill="%s"/>`+"\n",
			margemE, y, larg, cor(l.bits))
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#f4ead2">%.1f bits · nota %d</text>`+"\n",
			float64(margemE)+larg+8, y+17, l.bits, l.nota)
	}
	b.WriteString(`<text x="36" y="442" font-family="Georgia, serif" font-size="12" fill="#9fb4d8">Marcos: 28 muito fraca · 50 fraca · 75 razoável · 100 forte. Análise 100% local, sem gravar a senha.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
