# frontend

Site do LobbySheriff: Vue 3 + Vite + TypeScript, publicado no GitHub Pages em
<https://pgalocha.github.io/lobbysheriff/>.

## De onde vêm os dados

Não há servidor nem base de dados: o site lê ficheiros JSON estáticos.

| Pasta | Quando | Origem |
|---|---|---|
| `data/` | Produção (GitHub Pages) | Gerados de hora a hora pelo `go-stats-api export` no GitHub Actions, com a FACEIT real. **Não estão no repositório.** |
| [`public/mock/`](public/mock/) | `npm run dev` e testes | Dados de exemplo (nicks reais, números inventados). |

O formato está no contrato ([`contracts/openapi/go-stats-api.yaml`](../contracts/openapi/go-stats-api.yaml),
schemas `LobbyData` e `PlayerData`). Os tipos TypeScript são gerados a partir dele
(`npm run gen:types` → [`src/contract.gen.ts`](src/contract.gen.ts); nunca editar à mão) e o Go
valida o output do export e os dados de exemplo contra os mesmos schemas. É também o formato
previsto para a futura API, por isso, quando ela existir, só muda [`src/api.ts`](src/api.ts). A FACEIT nunca é chamada a partir do browser: a `FACEIT_API_KEY` só
existe no GitHub Actions (Environment `faceit`).

Ficheiros em `data/`:

- `lobby.json`: semana em curso, ranking e Galeria de Sheriffs.
- `players/<nick em minúsculas>.json`: perfil de cada jogador.
- `state.json`: estado que passa de uma execução para a seguinte (Sheriffs coroados e
  histórico diário de Elo). Cada execução lê-o do site publicado e guarda uma cópia como
  artefacto `state-backup` (90 dias).

## Páginas

| Rota | Página |
|---|---|
| `#/` | Lobby: líder da semana, ranking semanal, Galeria de Sheriffs (top 5 pontuações e top 3 títulos) |
| `#/jogador/<nick>` | Perfil: métricas da semana e lifetime, pontuação, Elo, últimas partidas |

As rotas usam `#` porque o GitHub Pages não reencaminha caminhos para o `index.html`.

## Regras do Sheriff

Calculadas no Go ([`internal/sheriff`](../services/go-stats-api/internal/sheriff/)); o
frontend só ordena para mostrar ([`src/lib/sheriff.ts`](src/lib/sheriff.ts)).

- Só partidas BO1 de matchmaking. Semana de segunda 00:00 a domingo 23:59, hora de Lisboa.
- Pontua quem tiver pelo menos 2 partidas na semana. Cada métrica (K/D, ADR, HS%, % de
  vitórias, MVPs por partida) vale a % do melhor do lobby; pesos iguais por agora.
- Ranking: pontuação descendente; empate, mais partidas.
- Coroação: a primeira execução depois de domingo 23:59 fecha a semana. Sem ninguém com o
  mínimo, não há Sheriff.
- Galeria: top 5 pontuações de sempre; top 3 em títulos (empate: maior pontuação semanal).

## Comandos

No Dev Container (tem Node 26), dentro de `frontend/`:

```bash
npm ci
npm run dev          # http://localhost:5173/lobbysheriff/ (dados de exemplo)
npm test             # vitest
npm run typecheck    # vue-tsc
npm run build        # gera dist/ (sem data/: essa vem do export)
npm run gen:types    # regenera src/contract.gen.ts depois de mudar o contrato
```

Sem Dev Container, num container descartável (a partir de `frontend/`):

```bash
docker run --rm -it -u "$(id -u):$(id -g)" -e HOME=/tmp -v "$PWD":/app -w /app -p 5173:5173 \
  node:26-bookworm sh -c 'npm ci && npm run dev -- --host 0.0.0.0'
```

## Deploy

[`.github/workflows/frontend.yml`](../.github/workflows/frontend.yml):

- Em cada PR: tipos, testes e build.
- Em cada push para `master`, de hora a hora (minuto 17) e com "Run workflow": export da
  FACEIT, build e publicação no GitHub Pages.

Para mudar o lobby, editar [`config/lobby.json`](../config/lobby.json). Os jogadores são
identificados pelo `player_id` da FACEIT (não muda quando mudam de nick); para o obter:
`go-stats-api faceit player <nick>`. O `nickname` no ficheiro é só para leitura: o site mostra
sempre o nick atual, e o export avisa quando difere.

## Últimas partidas no perfil

Cada partida mostra data e hora (Lisboa), resultado, **rating**, K/D/A, K/D, ADR, HS%, MVPs,
ícone do mapa e o link para a sala na FACEIT. O rating é o **Rating 1.0 da HLTV**, calculado
pelo export a partir de kills, mortes, rondas e multi-kills, porque a FACEIT não fornece rating
(sites como o da FACEIT Analyser usam variantes; os valores podem diferir ligeiramente). O Elo
de cada partida não existe na Data API da FACEIT.

### Recuperar o histórico

Se o `data/state.json` do site se perder, o workflow falha de propósito (para não recomeçar a
galeria do zero). Para recuperar: descarregar o artefacto `state-backup` da última execução
bem-sucedida e publicá-lo, ou pedir ajuda para o repor.
