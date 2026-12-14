package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 471 — Vigia de Senhas
A lanterna acende, a senha não sai da guarita: força de senhas 100% local.

Uso:
  ara471 demo              ronda com senhas fictícias (determinística)
  ara471 analise           lê a senha da entrada padrão (sem eco no terminal
                           quando digitada via tubo/arquivo) e analisa
  ara471 serve [porta]     guarita web em http://127.0.0.1:4710 (só local)
  ara471 grafico [arquivo] gera o SVG de entropia da demo
                           (padrão: assets/grafico.svg)
  ara471 versao            mostra a versão
  ara471 help              esta ajuda

Segurança: a senha analisada nunca é gravada em disco, nunca vai para log
e nunca é devolvida pela API. Por isso "analise" não aceita a senha como
argumento — argumento fica no histórico do shell e na lista de processos.
Exemplo:  printf '%s' 'minha-frase-secreta' | ./bin/ara471 analise
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 471 Vigia de Senhas %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analise", "analisar":
		if len(args) > 1 {
			fmt.Fprintln(os.Stderr, "erro: não passe a senha como argumento (fica no histórico e na lista de processos).")
			io.WriteString(os.Stderr, "Use: printf '%s' 'sua-senha' | ./bin/ara471 analise\n")
			os.Exit(2)
		}
		if err := comandoAnalise(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 4710
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

// comandoAnalise lê UMA linha da entrada (sem o \n final) e imprime a
// análise em JSON. A senha em si não aparece na saída.
func comandoAnalise(entrada io.Reader, saida io.Writer) error {
	leitor := bufio.NewReader(io.LimitReader(entrada, 4096))
	linha, err := leitor.ReadString('\n')
	if err != nil && linha == "" {
		return fmt.Errorf("nenhuma senha recebida na entrada padrão")
	}
	senha := strings.TrimRight(linha, "\r\n")
	a, err := analisar(senha)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(saida)
	enc.SetIndent("", "  ")
	return enc.Encode(a)
}
