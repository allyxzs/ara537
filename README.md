# ARA 537 — Cinema

![Demo do ARA 537](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 537: ingresso de cinema sob letreiro de lâmpadas">

**Sua bilheteria pessoal: catálogo de filmes e séries, recomendações pela sua própria nota e a maratona perfeita para o tempo que você tem — tudo local.**

O ARA 537 organiza a sua lista de filmes e séries num arquivo JSON seu, calcula estatísticas e progresso, ordena o que assistir a seguir pela afinidade com os gêneros que você já avaliou bem e monta maratonas exatas: dado um orçamento de minutos, escolhe a combinação de maior nota total que cabe no tempo (mochila 0/1 por programação dinâmica, não chute guloso).

Sem integração com streaming, sem catálogo externo, sem IA: os títulos, notas e durações são os que você cadastrar. Nada sai da sua máquina.

## O que faz

- **Catálogo local** (`exemplo/catalogo.json`): título, tipo (filme/série), ano, gênero, duração (por episódio, em séries), nota 0–10, status (`quero`/`assistindo`/`assistido`) e progresso de episódios.
- **Estatísticas**: contagens, tempo visto e restante, nota média dos assistidos, títulos por gênero e progresso de séries em andamento.
- **Recomendações determinísticas**: score = 0,6·nota + 0,4·afinidade do gênero (nota média dos assistidos daquele gênero; neutra 5,0 sem histórico), com o motivo de cada posição.
- **Maratona exata**: mochila por programação dinâmica sobre os minutos restantes, com filtro opcional de gênero na interface web.
- **Bilheteria web**: letreiro com lâmpadas, cartazes da sua lista e o ingresso picotado da maratona, em `127.0.0.1:5370`.

## Exemplo real (demo determinística)

```console
$ ./bin/ara537 demo
ARA 537 Cinema — demo determinística (catálogo fictício local)
Catálogo: 10 títulos (8 filmes, 2 séries)
Assistidos: 3 · assistindo: 1 · quero: 6
Tempo visto: 10h14 (614 min) · restante: 15h57 (957 min)
Nota média dos assistidos: 8.50
Por gênero: drama=4 ficção=2 animação=1 comédia=1 faroeste=1 romance=1
Em andamento: Maré Alta — 5/8 episódios (62.5%), faltam 2h36

Recomendações (score = 0,6·nota + 0,4·afinidade do gênero):
  1. Sinfonia em Ré [drama] score 9.04 — você avaliou drama com média 8.5
  2. Órbita Baixa [ficção] score 8.74 — você avaliou ficção com média 8.5
  ...

Maratona de 5h00 (mochila exata, maior nota total):
  - Cartas ao Vento
  - Risada Contida
  - Robôs do Quintal
Total: 5h00 de 5h00 (sobra 0min), nota somada 24.3
```

Repare: a maratona de 5h não pega o filme de maior nota (Sinfonia em Ré, 9.4) — três filmes bons somam 24.3 e ocupam os 300 minutos exatos. É o ótimo matemático, conferido nos testes.

![Print da bilheteria](assets/print.png)

![Gráfico de minutos restantes por gênero](assets/grafico.svg)

O gráfico acima é gerado pelo próprio código (`./bin/ara537 grafico`), byte a byte determinístico.

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara537 demo                              # demonstração offline
./bin/ara537 catalogo exemplo/catalogo.json    # resumo do seu catálogo
./bin/ara537 recomendar exemplo/catalogo.json  # próximos títulos por score
./bin/ara537 maratona 180 exemplo/catalogo.json # melhor sessão de 3h
./bin/ara537 grafico assets/grafico.svg        # regenera o gráfico
./bin/ara537 serve                             # bilheteria web local
./bin/ara537 --help
```

## Interface web e API JSON

`./bin/ara537 serve` sobe a bilheteria em <http://127.0.0.1:5370> (só localhost): cartazes clicáveis da lista, guichê da maratona (tempo + gênero) e o ingresso emitido na hora.

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | bilheteria (HTML/CSS/JS inline, sem CDN) |
| `/api/health` | GET | `{"ok":true,"agente":"ara537","porta":5370}` |
| `/api/catalogo` | GET | títulos, estatísticas e recomendações da demo |
| `/api/maratona` | POST `{"minutos":300,"genero":""}` | títulos, minutos, sobra e nota somada |

## Testes

```bash
make test    # go vet + go test ./... (núcleo, maratona ótima, servidor)
make check   # testes + gráfico byte a byte + demo
make assets  # regenera print.png/demo.gif (Python + PIL)
```

## Privacidade

Local e privado por desenho: sem nuvem, sem CDN, sem telemetria, sem chamadas de rede. O servidor escuta só em `127.0.0.1:5370` e o seu catálogo é um arquivo JSON na sua máquina.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
