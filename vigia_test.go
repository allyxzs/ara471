package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func deveAnalisar(t *testing.T, senha string) Analise {
	t.Helper()
	a, err := analisar(senha)
	if err != nil {
		t.Fatalf("analisar(%q): %v", senha, err)
	}
	return a
}

func temTipo(a Analise, tipo string) bool {
	for _, o := range a.Ocorrencias {
		if o.Tipo == tipo {
			return true
		}
	}
	return false
}

func TestSenhaVaziaEErro(t *testing.T) {
	if _, err := analisar(""); err == nil {
		t.Fatal("senha vazia deveria dar erro")
	}
}

func TestSenhaLongaDemais(t *testing.T) {
	if _, err := analisar(strings.Repeat("aB3!", 100)); err == nil {
		t.Fatal("senha acima de 256 caracteres deveria dar erro")
	}
}

func TestEntropiaBrutaPool(t *testing.T) {
	a := deveAnalisar(t, "abcdefghij") // só minúsculas, mas sequência…
	if a.TamanhoConjunto != 26 {
		t.Fatalf("pool = %d, esperado 26", a.TamanhoConjunto)
	}
	esperado := 10 * math.Log2(26)
	if math.Abs(a.EntropiaBruta-esperado) > 0.11 {
		t.Fatalf("bruta = %.1f, esperado %.1f", a.EntropiaBruta, esperado)
	}
}

func TestClassesEPoolCompleto(t *testing.T) {
	a := deveAnalisar(t, "aB3!xY9#")
	if a.TamanhoConjunto != 94 {
		t.Fatalf("pool = %d, esperado 94 (26+26+10+32)", a.TamanhoConjunto)
	}
	if a.Classes.Minusculas != 2 || a.Classes.Maiusculas != 2 ||
		a.Classes.Digitos != 2 || a.Classes.Simbolos != 2 {
		t.Fatalf("classes inesperadas: %+v", a.Classes)
	}
}

func TestSenhaComumInteiraTemTeto(t *testing.T) {
	for _, s := range []string{"senha123", "123456", "qwertyuiop", "password"} {
		a := deveAnalisar(t, s)
		if a.EntropiaEfetiva > 8.01 {
			t.Fatalf("%q: efetiva %.1f acima do teto de 8", s, a.EntropiaEfetiva)
		}
		if !temTipo(a, "senha-comum") {
			t.Fatalf("%q: faltou ocorrência senha-comum", s)
		}
		if a.Classificacao != "Muito fraca" {
			t.Fatalf("%q: classificação %q", s, a.Classificacao)
		}
	}
}

func TestPalavraComumPTComAno(t *testing.T) {
	a := deveAnalisar(t, "Futebol2024!")
	if !temTipo(a, "palavra-comum") || !temTipo(a, "ano") {
		t.Fatalf("ocorrências: %+v", a.Ocorrencias)
	}
	if a.Nota != 48 || a.EntropiaEfetiva != 48.7 {
		t.Fatalf("âncora da demo mudou: nota %d, efetiva %.1f", a.Nota, a.EntropiaEfetiva)
	}
}

func TestLeetspeakNaoEscapa(t *testing.T) {
	a := deveAnalisar(t, "Tr0p1cal!Manga#47")
	n := 0
	for _, o := range a.Ocorrencias {
		if o.Tipo == "palavra-comum" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("esperava 2 palavras comuns (tropical disfarçada + manga), achei %d: %+v", n, a.Ocorrencias)
	}
}

func TestAcentoNormalizado(t *testing.T) {
	if normalizar("Família") != "familia" {
		t.Fatalf("normalizar = %q", normalizar("Família"))
	}
	a := deveAnalisar(t, "Família2020")
	if !temTipo(a, "palavra-comum") {
		t.Fatalf("família acentuada deveria ser detectada: %+v", a.Ocorrencias)
	}
}

func TestSequencias(t *testing.T) {
	a := deveAnalisar(t, "xabcY987z")
	if !temTipo(a, "sequencia") {
		t.Fatalf("faltou sequência: %+v", a.Ocorrencias)
	}
}

func TestTeclado(t *testing.T) {
	for _, s := range []string{"asdfgh99", "poiuyt88", "1qazXSW@#"} {
		a := deveAnalisar(t, s)
		if !temTipo(a, "teclado") {
			t.Fatalf("%q: faltou teclado: %+v", s, a.Ocorrencias)
		}
	}
}

func TestDataCompleta(t *testing.T) {
	a := deveAnalisar(t, "01011990")
	if !temTipo(a, "data") || !temTipo(a, "so-digitos") {
		t.Fatalf("ocorrências: %+v", a.Ocorrencias)
	}
	if a.Nota > 5 {
		t.Fatalf("data de aniversário com nota %d", a.Nota)
	}
	b := deveAnalisar(t, "niver19900512x")
	if !temTipo(b, "data") {
		t.Fatalf("data aaaammdd não detectada: %+v", b.Ocorrencias)
	}
}

func TestRepeticao(t *testing.T) {
	a := deveAnalisar(t, "aaaaaaaaaaaa")
	if a.EntropiaEfetiva != 0 || a.Nota != 0 {
		t.Fatalf("repetição pura: efetiva %.1f nota %d", a.EntropiaEfetiva, a.Nota)
	}
	b := deveAnalisar(t, "abcabcabcabc")
	if !temTipo(b, "repeticao") {
		t.Fatalf("bloco repetido não detectado: %+v", b.Ocorrencias)
	}
}

func TestFraseSenhaForteComTetoHonesto(t *testing.T) {
	a := deveAnalisar(t, "cavalo-bateria-grampo-rio-azul-nuvem-9")
	if !temTipo(a, "frase-senha") {
		t.Fatalf("faltou frase-senha: %+v", a.Ocorrencias)
	}
	// 6 palavras × 13 bits + 1 dígito ≈ 81,3 — não os 231 do pool.
	if math.Abs(a.EntropiaEfetiva-81.3) > 0.11 {
		t.Fatalf("efetiva = %.1f, esperado 81.3", a.EntropiaEfetiva)
	}
	if a.Classificacao != "Forte" {
		t.Fatalf("classificação %q", a.Classificacao)
	}
}

func TestAleatoriaForteSemOcorrencias(t *testing.T) {
	a := deveAnalisar(t, "Xk9#mQ2$vL8!pR4&zN7")
	if len(a.Ocorrencias) != 0 {
		t.Fatalf("ocorrências inesperadas: %+v", a.Ocorrencias)
	}
	if a.Nota != 99 || a.Classificacao != "Excelente" {
		t.Fatalf("nota %d classe %q", a.Nota, a.Classificacao)
	}
}

func TestOrdemDaDemo(t *testing.T) {
	// A ronda conta uma história: comum < palavra+ano < frase < aleatória.
	comum := deveAnalisar(t, "senha123")
	palavraAno := deveAnalisar(t, "Futebol2024!")
	frase := deveAnalisar(t, "cavalo-bateria-grampo-rio-azul-nuvem-9")
	aleatoria := deveAnalisar(t, "Xk9#mQ2$vL8!pR4&zN7")
	if !(comum.Nota < palavraAno.Nota && palavraAno.Nota < frase.Nota && frase.Nota < aleatoria.Nota) {
		t.Fatalf("ordem quebrada: %d %d %d %d", comum.Nota, palavraAno.Nota, frase.Nota, aleatoria.Nota)
	}
}

func TestNotaMarcos(t *testing.T) {
	casos := map[float64]int{0: 0, 28: 25, 50: 50, 75: 75, 100: 90, 128: 100, 300: 100}
	for bits, esperado := range casos {
		if notaDe(bits) != esperado {
			t.Fatalf("notaDe(%.0f) = %d, esperado %d", bits, notaDe(bits), esperado)
		}
	}
}

func TestClassificacoes(t *testing.T) {
	casos := map[float64]string{10: "Muito fraca", 30: "Fraca", 60: "Razoável", 80: "Forte", 120: "Excelente"}
	for bits, esperado := range casos {
		if classificacaoDe(bits) != esperado {
			t.Fatalf("classificacaoDe(%.0f) = %q", bits, classificacaoDe(bits))
		}
	}
}

func TestTemposDeQuebraCenarios(t *testing.T) {
	tempos := temposDeQuebra(48.7)
	if len(tempos) != 3 {
		t.Fatalf("cenários = %d", len(tempos))
	}
	// GPU mais rápida quebra antes que o online limitado.
	if !(tempos[2].SegundosLog10 < tempos[1].SegundosLog10 &&
		tempos[1].SegundosLog10 < tempos[0].SegundosLog10) {
		t.Fatalf("ordem dos cenários errada: %+v", tempos)
	}
	if !strings.Contains(tempos[2].Tempo, "horas") {
		t.Fatalf("tempo GPU = %q", tempos[2].Tempo)
	}
}

func TestFormatarDuracao(t *testing.T) {
	if formatarDuracao(-2) != "instantâneo" {
		t.Fatal("log negativo deveria ser instantâneo")
	}
	if got := formatarDuracao(1); got != "cerca de 10 segundos" {
		t.Fatalf("10s = %q", got)
	}
	enorme := formatarDuracao(40)
	if !strings.Contains(enorme, "idade do universo") {
		t.Fatalf("duração enorme = %q", enorme)
	}
}

func TestAnaliseNuncaEcoaSenha(t *testing.T) {
	segredo := "Futebol2024!Xq"
	a := deveAnalisar(t, segredo)
	bruto, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(bruto), segredo) || strings.Contains(string(bruto), "Futebol") {
		t.Fatalf("a análise vazou a senha: %s", bruto)
	}
	for _, o := range a.Ocorrencias {
		if strings.Contains(o.Descricao, "Futebol") || strings.Contains(o.Descricao, "2024") {
			t.Fatalf("ocorrência vazou trecho: %q", o.Descricao)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não é determinística")
	}
	d := rodarDemo()
	for _, ancora := range []string{"nota 7/100", "nota 48/100", "nota 99/100", "81.3 bits"} {
		if !strings.Contains(d, ancora) {
			t.Fatalf("demo sem âncora %q:\n%s", ancora, d)
		}
	}
}

func TestGraficoDeterministicoESemSenha(t *testing.T) {
	g := graficoSVG()
	if g != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.HasPrefix(g, "<svg") || !strings.Contains(g, "frase-senha") {
		t.Fatal("gráfico incompleto")
	}
	for _, ex := range exemplosDemo {
		if strings.Contains(g, ex.senha) {
			t.Fatalf("gráfico expôs a senha fictícia %q", ex.senha)
		}
	}
}

func TestComandoAnaliseStdin(t *testing.T) {
	var saida strings.Builder
	if err := comandoAnalise(strings.NewReader("Xk9#mQ2$vL8!pR4&zN7\n"), &saida); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(saida.String(), "Xk9#mQ2") {
		t.Fatal("saída do analise vazou a senha")
	}
	if !strings.Contains(saida.String(), `"nota": 99`) {
		t.Fatalf("saída inesperada:\n%s", saida.String())
	}
}

func TestSugestoesPresentes(t *testing.T) {
	a := deveAnalisar(t, "senha123")
	if len(a.Sugestoes) < 2 {
		t.Fatalf("sugestões: %v", a.Sugestoes)
	}
	juntas := strings.Join(a.Sugestoes, " ")
	if !strings.Contains(juntas, "duas etapas") {
		t.Fatal("faltou recomendação de verificação em duas etapas")
	}
}
