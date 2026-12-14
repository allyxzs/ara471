package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Detecção de padrões previsíveis. Nenhuma descrição inclui o trecho da
// senha — só tipo, posição (1-based) e tamanho — para a análise poder ser
// mostrada, registrada no livro de ocorrências e devolvida pela API sem
// vazar a senha.

// palavrasComuns: vocabulário que aparece em senhas brasileiras e nas
// listas de ataque em português (nomes, times, afetos, religião, lugares).
var palavrasComuns = []string{
	"senha", "futebol", "amor", "brasil", "deus", "jesus", "familia",
	"maria", "joao", "ana", "pedro", "lucas", "gabriel", "rafael",
	"carlos", "fernanda", "juliana", "marcos", "paulo", "andre",
	"flamengo", "corinthians", "palmeiras", "saopaulo", "santos",
	"gremio", "atletico", "botafogo", "vasco", "cruzeiro",
	"princesa", "gatinha", "gatinho", "teamo", "saudade", "felicidade",
	"vitoria", "campeao", "guerreiro", "estrela", "anjo", "anjinha",
	"cachorro", "gato", "cavalo", "borboleta", "flor", "rosa",
	"verao", "inverno", "praia", "sol", "lua", "mar", "rio",
	"chocolate", "cafe", "cerveja", "pizza", "musica", "rock",
	"admin", "administrador", "usuario", "login", "acesso", "teste",
	"mudar", "trocar", "segredo", "mestre", "chefe", "empresa",
	"password", "welcome", "monkey", "dragon", "master", "sunshine",
	"princess", "football", "baseball", "superman", "batman",
	"liberdade", "esperanca", "alegria", "paz", "vida", "sonho",
	"cristo", "igreja", "biblia", "aniversario", "casamento",
	"mamae", "papai", "filho", "filha", "bebe", "nenem",
	"branco", "preto", "azul", "verde", "vermelho", "amarelo",
	"tropical", "banana", "manga", "laranja", "morango",
	"computador", "internet", "celular", "telefone",
}

// senhasComunsInteiras: a senha inteira (normalizada) está nas listas
// mais testadas do mundo — teto duro de entropia efetiva.
var senhasComunsInteiras = map[string]bool{
	"123456": true, "123456789": true, "12345678": true, "12345": true,
	"1234567": true, "123123": true, "111111": true, "654321": true,
	"qwerty": true, "qwerty123": true, "password": true, "senha": true,
	"senha123": true, "admin": true, "admin123": true, "letmein": true,
	"abc123": true, "123qwe": true, "iloveyou": true, "teamo": true,
	"futebol": true, "brasil": true, "mudar123": true, "123mudar": true,
	"102030": true, "112233": true, "121212": true, "123321": true,
	"000000": true, "123456a": true, "qwertyuiop": true, "asdfghjkl": true,
}

var fileirasTeclado = []string{
	"qwertyuiop", "asdfghjkl", "zxcvbnm",
	"1qaz", "2wsx", "3edc", "4rfv", "5tgb", "6yhn", "7ujm",
}

// normalizar baixa a caixa, tira acentos e desfaz o leetspeak óbvio
// (0→o, 1→i, 3→e, 4→a, 5→s, 7→t, @→a, $→s) para a palavra conhecida
// não escapar só porque trocou uma letra por número.
func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'ñ':
			r = 'n'
		case '0':
			r = 'o'
		case '1':
			r = 'i'
		case '3':
			r = 'e'
		case '4', '@':
			r = 'a'
		case '5', '$':
			r = 's'
		case '7':
			r = 't'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// detectarPadroes devolve ocorrências, penalidade total em bits e um teto
// de entropia efetiva (-1 = sem teto).
func detectarPadroes(senha string, runas []rune, cl Classes, bruta float64) ([]Ocorrencia, float64, float64) {
	var oc []Ocorrencia
	penalidade := 0.0
	teto := -1.0
	add := func(tipo, desc string, pen float64) {
		oc = append(oc, Ocorrencia{Tipo: tipo, Descricao: desc, Penalidade: arred1(pen)})
		penalidade += pen
	}

	norm := normalizar(senha)
	// Só letras da versão normalizada, para achar a palavra mesmo com
	// dígitos e símbolos colados nas pontas (Futebol2024! → futebol).
	soLetras := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, norm)

	brutaMinuscula := strings.ToLower(senha)
	if senhasComunsInteiras[brutaMinuscula] || senhasComunsInteiras[norm] {
		add("senha-comum", "A senha inteira está entre as mais testadas do mundo; é das primeiras tentativas de qualquer ataque (teto de 8 bits; a diferença entra nas penalidades).", 0)
		teto = 8
	} else {
		achadas := 0
		for _, p := range palavrasComuns {
			if len(p) >= 4 && strings.Contains(soLetras, p) {
				achadas++
				if achadas <= 3 {
					add("palavra-comum", fmt.Sprintf("Contém uma palavra comum em português de %d letras (contando trocas óbvias de letra por número).", len(p)), 18)
				}
			}
		}
		if achadas > 3 {
			add("palavra-comum", fmt.Sprintf("E mais %d palavras comuns além das três primeiras.", achadas-3), float64(achadas-3)*18)
		}
		// Frase-senha de verdade tem várias palavras: se há 4+ palavras
		// separadas e comprimento, a penalidade por palavra cai — é o
		// desenho recomendado, não um atalho de atacante.
		if ehFraseSenha(senha) {
			// Frase-senha não é sorteio caractere a caractere: o teto
			// honesto é ~13 bits por palavra (vocabulário de ~8 mil
			// palavras, como no Diceware) + os dígitos colados.
			palavras := contarPalavrasFrase(senha)
			tetoFrase := float64(palavras)*13 + float64(cl.Digitos)*3.3
			if teto < 0 || tetoFrase < teto {
				teto = tetoFrase
			}
			reembolso := penalidade * 0.75
			penalidade -= reembolso
			oc = append(oc, Ocorrencia{
				Tipo:       "frase-senha",
				Descricao:  fmt.Sprintf("Frase-senha de %d palavras: a entropia é limitada a cerca de 13 bits por palavra, não ao sorteio de cada caractere (a diferença entra nas penalidades).", palavras),
				Penalidade: arred1(-reembolso),
			})
		}
	}

	// Sequências crescentes/decrescentes (abc, 321) de 3+.
	for _, seq := range sequencias(runas) {
		sentido := "crescente"
		if seq.decrescente {
			sentido = "decrescente"
		}
		add("sequencia", fmt.Sprintf("Sequência %s de %d caracteres a partir da posição %d.", sentido, seq.tamanho, seq.inicio+1),
			float64(seq.tamanho-2)*4)
	}

	// Fileiras e colunas do teclado (qwerty, asdf, 1qaz…), nos dois sentidos.
	for _, t := range trechosTeclado(norm) {
		add("teclado", fmt.Sprintf("Desenho de teclado de %d caracteres a partir da posição %d.", t.tamanho, t.inicio+1),
			float64(t.tamanho-2)*4)
	}

	// Repetição do mesmo caractere (aaa) de 3+.
	for i := 0; i < len(runas); {
		j := i + 1
		for j < len(runas) && runas[j] == runas[i] {
			j++
		}
		if j-i >= 3 {
			add("repeticao", fmt.Sprintf("O mesmo caractere repetido %d vezes a partir da posição %d.", j-i, i+1),
				float64(j-i-2)*3)
		}
		i = j
	}

	// Bloco repetido cobrindo a senha toda (abcabcabc).
	if periodo := periodoRepetido(runas); periodo > 0 {
		add("repeticao", fmt.Sprintf("A senha é um bloco de %d caracteres repetido %d vezes.", periodo, len(runas)/periodo),
			bruta*0.5)
	}

	// Datas e anos.
	if tipo, desc, pen, ok := detectarData(senha); ok {
		add(tipo, desc, pen)
	}

	if cl.Digitos == len(runas) && len(runas) > 0 {
		add("so-digitos", "Só dígitos: o conjunto de busca é o menor possível para este comprimento.", 5)
	}
	if len(runas) < 8 {
		add("curta", fmt.Sprintf("Comprimento de %d caracteres, abaixo do mínimo de 8 recomendado.", len(runas)), 0)
	}
	return oc, penalidade, teto
}

func contarPalavrasFrase(senha string) int {
	campos := strings.FieldsFunc(senha, func(r rune) bool {
		return r == ' ' || r == '-' || r == '_' || r == '.'
	})
	n := 0
	for _, c := range campos {
		letras := 0
		for _, r := range c {
			if unicode.IsLetter(r) {
				letras++
			}
		}
		if letras >= 3 {
			n++
		}
	}
	return n
}

func ehFraseSenha(senha string) bool {
	campos := strings.FieldsFunc(senha, func(r rune) bool {
		return r == ' ' || r == '-' || r == '_' || r == '.'
	})
	if len(campos) < 4 {
		return false
	}
	letras := 0
	for _, c := range campos {
		if len([]rune(c)) >= 3 {
			letras++
		}
	}
	return letras >= 4 && len([]rune(senha)) >= 20
}

type trecho struct {
	inicio, tamanho int
	decrescente     bool
}

func sequencias(runas []rune) []trecho {
	var out []trecho
	i := 0
	for i < len(runas)-1 {
		d := runas[i+1] - runas[i]
		if (d == 1 || d == -1) && mesmaFamilia(runas[i], runas[i+1]) {
			j := i + 1
			for j < len(runas)-1 && runas[j+1]-runas[j] == d && mesmaFamilia(runas[j], runas[j+1]) {
				j++
			}
			if j-i+1 >= 3 {
				out = append(out, trecho{inicio: i, tamanho: j - i + 1, decrescente: d < 0})
			}
			i = j
		} else {
			i++
		}
	}
	return out
}

func mesmaFamilia(a, b rune) bool {
	return (unicode.IsDigit(a) && unicode.IsDigit(b)) ||
		(unicode.IsLetter(a) && unicode.IsLetter(b) &&
			unicode.IsUpper(a) == unicode.IsUpper(b))
}

func trechosTeclado(norm string) []trecho {
	runas := []rune(norm)
	var out []trecho
	usado := make([]bool, len(runas))
	for _, fileira := range fileirasTeclado {
		for _, alvo := range []string{fileira, inverter(fileira)} {
			ar := []rune(alvo)
			for tam := len(ar); tam >= 3; tam-- {
				for ini := 0; ini+tam <= len(ar); ini++ {
					sub := string(ar[ini : ini+tam])
					pos := 0
					for {
						idx := strings.Index(string(runas[pos:]), sub)
						if idx < 0 {
							break
						}
						inicio := pos + len([]rune(string(runas[pos:])[:idx]))
						livre := true
						for k := inicio; k < inicio+tam && k < len(usado); k++ {
							if usado[k] {
								livre = false
							}
						}
						if livre && inicio+tam <= len(runas) {
							out = append(out, trecho{inicio: inicio, tamanho: tam})
							for k := inicio; k < inicio+tam; k++ {
								usado[k] = true
							}
						}
						pos = inicio + 1
						if pos >= len(runas) {
							break
						}
					}
				}
			}
		}
	}
	return out
}

func inverter(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func periodoRepetido(runas []rune) int {
	n := len(runas)
	for p := 1; p <= n/2; p++ {
		if n%p != 0 {
			continue
		}
		ok := true
		for i := p; i < n; i++ {
			if runas[i] != runas[i%p] {
				ok = false
				break
			}
		}
		if ok && n/p >= 2 {
			return p
		}
	}
	return 0
}

// detectarData procura data completa (ddmmaaaa, aaaammdd, ddmmaa) e,
// na falta dela, um ano solto entre 1900 e 2099.
func detectarData(senha string) (string, string, float64, bool) {
	digitos := []rune{}
	for _, r := range senha {
		if unicode.IsDigit(r) {
			digitos = append(digitos, r)
		}
	}
	d := string(digitos)
	num := func(s string) int {
		n := 0
		for _, r := range s {
			n = n*10 + int(r-'0')
		}
		return n
	}
	// Janelas de 8 dígitos que formam data válida.
	for i := 0; i+8 <= len(d); i++ {
		w := d[i : i+8]
		dia, mes, ano := num(w[0:2]), num(w[2:4]), num(w[4:8])
		ano2, mes2, dia2 := num(w[0:4]), num(w[4:6]), num(w[6:8])
		if dia >= 1 && dia <= 31 && mes >= 1 && mes <= 12 && ano >= 1900 && ano <= 2099 {
			return "data", "Contém uma data completa (dia, mês e ano) — aniversários são palpites clássicos.", 20, true
		}
		if dia2 >= 1 && dia2 <= 31 && mes2 >= 1 && mes2 <= 12 && ano2 >= 1900 && ano2 <= 2099 {
			return "data", "Contém uma data completa (ano, mês e dia) — aniversários são palpites clássicos.", 20, true
		}
	}
	for i := 0; i+6 <= len(d); i++ {
		w := d[i : i+6]
		dia, mes := num(w[0:2]), num(w[2:4])
		if dia >= 1 && dia <= 31 && mes >= 1 && mes <= 12 && len(d) == 6 {
			return "data", "Os seis dígitos formam uma data curta (dia, mês e ano de dois dígitos).", 15, true
		}
	}
	for i := 0; i+4 <= len(d); i++ {
		ano := num(d[i : i+4])
		if ano >= 1900 && ano <= 2099 {
			return "ano", "Contém um ano entre 1900 e 2099, palpite clássico colado no fim da senha.", 12, true
		}
	}
	return "", "", 0, false
}
