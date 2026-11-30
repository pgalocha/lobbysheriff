# frontend

Site do LobbySheriff: Vue 3 + Vite + TypeScript, publicado no GitHub Pages em
<https://pgalocha.github.io/lobbysheriff/>.

## Fase atual: dados de exemplo

O site lê ficheiros JSON estáticos em [`public/mock/`](public/mock/): `lobby.json` e
`players/<nick em minúsculas>.json`. Os nicks são os do lobby fixo; os números são
inventados. O formato (em [`src/types.ts`](src/types.ts)) segue o das futuras respostas da
API do `go-stats-api`, em snake_case. Quando a API existir, só muda [`src/api.ts`](src/api.ts).

A FACEIT nunca é chamada a partir do browser: a `FACEIT_API_KEY` só existe no backend.

## Páginas

| Rota | Página |
|---|---|
| `#/` | Lobby: líder da semana, ranking semanal, Galeria de Sheriffs (top 5 pontuações e top 3 títulos) |
| `#/jogador/<nick>` | Perfil: métricas da semana e lifetime, pontuação, Elo, últimas partidas |

As rotas usam `#` porque o GitHub Pages não reencaminha caminhos para o `index.html`.

## Regras do Sheriff no frontend ([`src/lib/sheriff.ts`](src/lib/sheriff.ts))

- Ranking: pontuação descendente; empate, mais partidas. Abaixo do mínimo (2 partidas) fica
  no fim, sem posição.
- Top 5: melhores pontuações semanais de sempre, descendente.
- Top 3 títulos: mais títulos, descendente; empate, maior pontuação semanal.

## Comandos

No Dev Container (tem Node 26), dentro de `frontend/`:

```bash
npm ci
npm run dev          # http://localhost:5173/lobbysheriff/
npm test             # vitest
npm run typecheck    # vue-tsc
npm run build        # gera dist/
```

Sem Dev Container, num container descartável (a partir de `frontend/`):

```bash
docker run --rm -it -u "$(id -u):$(id -g)" -e HOME=/tmp -v "$PWD":/app -w /app -p 5173:5173 \
  node:26-bookworm sh -c 'npm ci && npm run dev -- --host 0.0.0.0'
```

## Deploy

O workflow [`.github/workflows/frontend.yml`](../.github/workflows/frontend.yml) corre tipos,
testes e build em cada PR, e publica no GitHub Pages em cada push para `master`.
