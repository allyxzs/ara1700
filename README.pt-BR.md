# ARA 1700 — Estrategista · Futebol

[English](README.md) · **Português** · [Español](README.es.md)

![Demo do ARA 1700](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 1700">

> Leitura de jogo e estratégia para quem joga e para quem torce.

O ARA 1700 transforma um retrato da partida — minuto, placar, formações, xG,
chutes, posse, pressão, inclinação de campo, fadiga e canais de ataque — numa
leitura tática: probabilidades do resultado final (modelo de Poisson nos
minutos restantes), chances do próximo gol, momentum dos últimos 15 minutos,
índices de controle/ameaça, o canal fraco do adversário para atacar e
recomendações priorizadas (proteja a vantagem, corra atrás, pernas frescas,
freie o momentum deles…). Local e privado: roda só em `127.0.0.1:17000`, só
biblioteca padrão, zero dependências, sem telemetria, nada sai da sua máquina.

## O que ele faz

- **Probabilidades de resultado** — os gols esperados restantes misturam a
  média da liga (1,35/90) com as chances que cada equipe realmente criou,
  ajustadas pelo estado do jogo (atrás acelera, na frente protege) e pela
  fadiga; as duas distribuições de Poisson são combinadas sobre o placar atual.
- **Momentum** — participação nos últimos 15 minutos, com xG pesando mais que
  chutes brutos.
- **Índices** — controle (posse, inclinação de campo, precisão de passe),
  ameaça (xG e chutes por 90), qualidade do chute (xG/chute) e finalização
  (gols − xG).
- **Duelo de canais** — seus canais de ataque espelhados contra onde o
  adversário concede xG, nomeando o canal fraco e sua vantagem.
- **Recomendações** — 17 regras codificadas com prioridades, totalmente
  traduzidas na interface (EN/PT/ES).
- **Prancheta tática** — as duas formações desenhadas no campo, com painel
  "e se…": arraste o minuto, mude o placar ou uma formação e recalcule.

## Demo (dados fictícios, data de referência 2026-12-18)

```text
$ ./bin/ara1700 demo --lang pt
ARA 1700 — Estrategista · Futebol (demo, 2026-12-18)
Verde FC 2-1 Azul EC · minute 67 · late · momentum: away
- Verde FC  4-3-3  xG 1.84  shotQ 0.15  finishing +0.16  control 62  threat 81  momentum 27  weak channel: direita (edge 36)
- Azul EC   4-2-3-1  xG 1.21  shotQ 0.13  finishing -0.21  control 51  threat 56  momentum 73  weak channel: centro (edge 37)
win 74.8% · draw 19.8% · away 5.5% | next goal: home 34.2% away 30.5% none 35.4%
  [76] Verde FC: Freie o momentum deles: baixe o ritmo, faltas táticas, posse de bola
  [70] Azul EC: O momentum é seu: pressione forte os próximos cinco minutos
  [68] Azul EC: Pernas frescas: fadiga alta, substitua primeiro os pontas
  [66] Azul EC: Ataque o canal fraco (centro)
  [60] Azul EC: A pressão vai cair: escolha gatilhos em vez de perseguir tudo
  [58] Azul EC: Risco disciplinar: três ou mais amarelos, evite duelos de quem já tem cartão
```

![Interface do ARA 1700](assets/print.png)

![Gráfico da leitura da partida](assets/grafico.svg)

## Como rodar

Requer Go 1.22+.

```sh
./bin/ara1700 demo                        # demo determinística offline
./bin/ara1700 demo --lang pt              # CLI em português (en|pt|es)
./bin/ara1700 analyze exemplo/partida.json
./bin/ara1700 grafico assets/grafico.svg  # gráfico gerado pelo próprio código
./bin/ara1700 serve                       # http://127.0.0.1:17000
./bin/ara1700 --version
make check                                # vet + testes + diff do gráfico + demo + exemplo
```

A interface web é totalmente trilíngue — inglês por padrão, com seletor
EN/PT/ES visível e preferência salva no `localStorage`.

## API

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1700","porta":17000}` |
| `GET /api/demo` | Leitura completa da partida fictícia da demo (JSON) |
| `POST /api/analyze` | Retrato da partida em JSON (veja `exemplo/partida.json`) → leitura em JSON |

## Testes

```sh
make test   # go vet + go test ./... -count=1
```

Os testes cobrem leitura de formações, soma das probabilidades, segurança da
vantagem no fim, momentum, duelo de canais, validação, a API HTTP e o contrato
trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor + preferência
salva, três READMEs linkados).

## Privacidade

Local por desenho: o servidor escuta só em `127.0.0.1:17000`, sem requisições
externas, sem CDN, sem contas e sem telemetria. Seus dados de partida nunca
saem da máquina.

## Limites honestos

- Ajuda de leitura, não bola de cristal: o modelo de Poisson usa só o retrato
  que você fornece — sem qualidade dos jogadores, expulsões no meio do modelo,
  clima ou dados de casas de aposta. Probabilidades são estimativas, nunca
  garantias.
- **Nunca é dica de aposta.** Nada aqui deve ser usado para apostar.
- Canais e índices são tão bons quanto as estatísticas que você alimenta.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
