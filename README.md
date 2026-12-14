<p align="center">
  <img src="assets/logo.svg" width="180" alt="Guarita do vigia noturno com a lanterna acesa">
</p>

<h1 align="center">ARA 471 — Vigia de Senhas</h1>

<p align="center"><em>A lanterna acende, a senha não sai da guarita.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Ronda de demonstração: cada senha fictícia entra no livro de ocorrências e a lanterna muda de cor conforme a nota">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Guarita do vigia ao lado do livro de ocorrências com as notas da ronda">
</p>

O **Vigia de Senhas** mede a força de uma senha **100% na sua máquina**:
entropia, padrões previsíveis (palavras comuns em português, sequências,
desenhos de teclado, datas, repetições), nota de 0 a 100 e tempo estimado
de quebra em três cenários de ataque. A senha analisada **nunca é gravada
em disco, nunca vai para log e nunca é devolvida pela API** — o livro de
ocorrências guarda o parecer, não a senha.

É o agente **471** da família ARA de ferramentas de desenvolvimento
locais e privadas: Go só com a biblioteca padrão, sem rede, sem nuvem,
sem conta, sem telemetria.

## A ronda de demonstração

`./bin/ara471 demo` examina oito senhas **fictícias** (inventadas para a
demo, nunca foram de ninguém) e imprime sempre os mesmos valores, em
qualquer máquina ou clone:

| Senha fictícia | Nota | Classe | Entropia efetiva | O que o vigia viu |
|---|---|---|---|---|
| `senha123` | 7/100 | Muito fraca | 8,0 bits | está entre as mais testadas do mundo |
| `Futebol2024!` | 48/100 | Fraca | 48,7 bits | palavra comum em PT + ano (GPU: ~6,2 horas) |
| `qwertyuiop` | 7/100 | Muito fraca | 8,0 bits | fileira do teclado, senha comum inteira |
| `01011990` | 1/100 | Muito fraca | 1,6 bits | data completa, só dígitos |
| `aaaaaaaaaaaa` | 0/100 | Muito fraca | 0,0 bits | repetição pura |
| `Tr0p1cal!Manga#47` | 75/100 | Forte | 75,4 bits | duas palavras comuns, mas comprimento ajuda |
| `cavalo-bateria-grampo-rio-azul-nuvem-9` | 79/100 | Forte | 81,3 bits | frase-senha de 6 palavras (~13 bits/palavra) |
| `Xk9#mQ2$vL8!pR4&zN7` | 99/100 | Excelente | 124,5 bits | nenhuma ocorrência — ronda tranquila |

A lição da ronda: **comprimento e imprevisibilidade vencem símbolos
forçados**. `Futebol2024!` tem maiúscula, dígitos e exclamação — e
continua fraca, porque palavra conhecida + ano é exatamente o que as
listas de ataque testam primeiro.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico de barras da entropia efetiva das senhas fictícias da demo">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara471 demo      # ronda com as senhas fictícias
./bin/ara471 serve     # guarita web em http://127.0.0.1:4710
./bin/ara471 help      # ajuda completa
```

O lançador `bin/ara471` compila o binário na primeira chamada (e quando
o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`.

### Analisar uma senha sua (sem deixar rastro)

```sh
printf '%s' 'minha-frase-secreta' | ./bin/ara471 analise
```

O comando `analise` lê a senha da **entrada padrão** e imprime a análise
em JSON. Ele **recusa** a senha como argumento de propósito: argumento
fica no histórico do shell e na lista de processos da máquina. A saída
também não contém a senha — as ocorrências citam tipo, posição e
tamanho do padrão, jamais o trecho.

## A guarita web

`./bin/ara471 serve` acende a guarita em **http://127.0.0.1:4710** —
só nesta máquina, nunca na rede. A interface é a guarita do vigia
noturno: telhado de zinco, parede de tábuas, janela acesa com a silhueta
do vigia, lanterna que balança no poste e **muda de cor e brilho
conforme a nota**, e ao lado o **livro de ocorrências** de capa dura,
com linhas pautadas e margem vermelha, onde o parecer é registrado com
carimbo da classificação. Tudo desenhado à mão em CSS/SVG, fontes do
sistema, zero CDN — funciona offline.

### API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a guarita (HTML) |
| `/api/saude` | GET | `{"status":"ok", ...}` |
| `/api/demo` | GET | as 8 senhas fictícias já analisadas |
| `/api/analisar` | POST | `{"senha":"..."}` → análise completa, **sem ecoar a senha** |

Respostas: `200` sucesso, `400` JSON/campo inválido ou senha vazia/longa
demais (máx. 256 caracteres), `404` rota desconhecida, `405` método
errado. O corpo do POST é limitado a 4 KB, toda resposta leva
`Cache-Control: no-store` e o servidor **não registra requisições**.

```sh
curl -s -X POST http://127.0.0.1:4710/api/analisar \
  -H 'Content-Type: application/json' \
  -d '{"senha":"Futebol2024!"}'
```

```json
{
  "comprimento": 12,
  "tamanho_conjunto": 94,
  "entropia_bruta_bits": 78.7,
  "penalidades_bits": 30,
  "entropia_efetiva_bits": 48.7,
  "nota": 48,
  "classificacao": "Fraca",
  "ocorrencias": [
    {"tipo": "palavra-comum", "descricao": "Contém uma palavra comum em português de 7 letras (contando trocas óbvias de letra por número).", "penalidade_bits": 18},
    {"tipo": "ano", "descricao": "Contém um ano entre 1900 e 2099, palpite clássico colado no fim da senha.", "penalidade_bits": 12}
  ],
  "tempos_quebra": [
    {"cenario": "Online, com limite de tentativas", "tempo": "cerca de 702 mil anos"},
    {"cenario": "Offline, hash forte (bcrypt/argon2)", "tempo": "cerca de 702 anos"},
    {"cenario": "Offline, GPU rápida (hash fraco)", "tempo": "cerca de 6,2 horas"}
  ]
}
```

## Como o vigia mede

1. **Entropia bruta** = comprimento × log₂(tamanho do conjunto de
   caracteres usados): minúsculas 26, maiúsculas 26, dígitos 10,
   símbolos 32, espaço 1, outros sinais Unicode 50 (aproximação).
2. **Penalidades** por padrão previsível, em bits:
   - palavra comum em português (lista própria com nomes, times, afetos,
     lugares…; acentos removidos e leetspeak óbvio desfeito — `Tr0p1cal`
     não escapa): **−18 por palavra**;
   - sequência crescente/decrescente (`abc`, `321`): **−4 por caractere
     além do segundo**;
   - desenho de teclado, fileiras e colunas (`qwerty`, `asdf`, `1qaz`),
     nos dois sentidos: **−4 por caractere além do segundo**;
   - repetição do mesmo caractere: **−3 por repetição além da segunda**;
     bloco repetido cobrindo a senha toda: **−metade da entropia bruta**;
   - data completa (ddmmaaaa, aaaammdd): **−20**; data curta: **−15**;
     ano solto 1900–2099: **−12**; só dígitos: **−5**.
3. **Tetos honestos**: se a senha inteira está entre as mais testadas do
   mundo (`senha123`, `qwertyuiop`…), a entropia efetiva é limitada a
   **8 bits** — não importa o conjunto. Frase-senha (4+ palavras) é
   limitada a **~13 bits por palavra** (vocabulário de ~8 mil palavras,
   como no Diceware) + dígitos: ela não é sorteio caractere a caractere,
   e o vigia não finge que é.
4. **Nota 0–100** por interpolação entre marcos: 28 bits → 25,
   50 → 50, 75 → 75, 100 → 90, 128 → 100. Classificação: abaixo de 28
   *Muito fraca*, 28–49 *Fraca*, 50–74 *Razoável*, 75–99 *Forte*,
   100+ *Excelente*.
5. **Tempo de quebra** = metade do espaço de busca, 2^(bits−1)
   tentativas, em três cenários: online com limite (10/s), offline com
   hash forte tipo bcrypt/argon2 (10 mil/s) e offline com GPU rápida
   contra hash fraco (10 bilhões/s). Calculado em log₁₀ para senhas
   fortes não estourarem a conta.

## Privacidade, por desenho

- A senha vive só na memória durante a análise; nada é gravado em disco.
- O servidor não tem log de acesso e escuta só em `127.0.0.1:4710`.
- A API nunca devolve a senha nem trechos dela (há teste garantindo isso).
- `analise` recusa senha como argumento (histórico do shell / `ps`).
- A página não usa fontes, scripts ou imagens externas e não guarda
  nada no navegador (sem `localStorage`); o botão *apagar do livro*
  limpa campo e resultado.

Mesmo assim, o conselho de sempre vale: **não digite sua senha real em
site nenhum** — nem neste, se ele não estiver rodando na sua máquina a
partir deste código. Para testar, use as fictícias da demo.

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico byte a byte + demo
```

31 testes cobrem entropia e conjunto, teto de senha comum, palavra em PT
com acento e leetspeak, sequências, teclado, datas, repetições,
frase-senha, marcos de nota, tempos de quebra, determinismo da demo e
do gráfico, **não-vazamento da senha** na análise/API/CLI e os status
200/400/404/405. O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda
tudo isso e confere `assets/grafico.svg` byte a byte contra o gerado
pelo próprio código.

## Estrutura

```
ara471/
├── bin/ara471            lançador (compila e executa)
├── main.go               CLI: demo, analise, serve, grafico, help
├── vigia.go              entropia, nota, classificação, tempos de quebra
├── padroes.go            palavras comuns PT, sequências, teclado, datas
├── demo.go               ronda determinística com senhas fictícias
├── grafico.go            SVG de entropia gerado pelo próprio código
├── web.go                servidor 127.0.0.1:4710 e API JSON
├── pagina.go             a guarita e o livro de ocorrências (CSS/SVG)
├── vigia_test.go         testes do núcleo
├── web_test.go           testes da API
├── exemplo/              senhas fictícias para experimentar
├── tools/make_assets.py  gera print.png e demo.gif da saída real da demo
└── assets/               logo.svg, grafico.svg, print.png, demo.gif
```

## Limitações honestas

- É uma **estimativa**, não uma garantia: o modelo de conjunto supõe
  sorteio uniforme e as penalidades são heurísticas calibradas à mão,
  não o resultado de um ataque real com dicionários completos (a lista
  de palavras comuns é curada e pequena perto de uma wordlist de ataque).
- Não sabe se a senha **já vazou** em algum incidente — isso exigiria
  consultar uma base externa, o que quebraria a regra de nada sair da
  máquina. Senha forte mas reutilizada continua sendo risco.
- Não avalia o contexto: nome do serviço, do usuário ou da empresa na
  senha só é pego se estiver na lista de palavras comuns.
- Os tempos de quebra dependem das taxas assumidas; hardware e hashes
  reais variam muito. Use como ordem de grandeza para decidir, não como
  promessa.
- Força não substitui o resto: senha única por serviço, gerenciador de
  senhas e verificação em duas etapas continuam indispensáveis.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
