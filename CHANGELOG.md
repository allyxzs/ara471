# Changelog

## 1.0.0 — 2026-12-14

- Lançamento do ARA 471 — Vigia de Senhas (Go, só biblioteca padrão).
- Análise 100% local de força de senhas: entropia bruta/efetiva, nota
  0–100, classificação e tempo estimado de quebra em três cenários
  (online limitado, offline com hash forte, offline com GPU rápida).
- Detecção de padrões: senhas mais testadas do mundo, palavras comuns em
  português (com acento e leetspeak óbvio desfeitos), sequências,
  fileiras/colunas de teclado, repetições, datas e anos, só-dígitos.
- Frase-senha com teto honesto de ~13 bits por palavra (estilo Diceware).
- Privacidade por desenho: a senha nunca é gravada, registrada em log nem
  devolvida pela API; ocorrências citam tipo, posição e tamanho, jamais
  o trecho. `analise` lê da entrada padrão e recusa senha como argumento.
- Guarita web em `127.0.0.1:4710`: guarita de vigia noturno com lanterna
  que muda de cor/brilho com a nota e livro de ocorrências; API JSON com
  200/400/404/405, corpo limitado e `Cache-Control: no-store`.
- CLI `demo` (determinística, senhas fictícias), `analise`, `serve`,
  `grafico`, `versao` e `help`; gráfico SVG gerado pelo próprio código.
