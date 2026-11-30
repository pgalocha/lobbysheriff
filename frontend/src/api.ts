import type { LobbyData, PlayerData } from './types'

/** O recurso pedido não existe (ex.: jogador sem perfil). */
export class NotFoundError extends Error {}

// Na fase atual os dados são ficheiros estáticos em public/mock/.
const dataBase = `${import.meta.env.BASE_URL}mock/`

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(dataBase + path)
  // O servidor de desenvolvimento do Vite responde 200 com o index.html a
  // caminhos inexistentes; uma resposta que não é JSON conta como 404.
  const isJSON = res.headers.get('content-type')?.includes('json') ?? false
  if (res.status === 404 || (res.ok && !isJSON)) {
    throw new NotFoundError(path)
  }
  if (!res.ok) {
    throw new Error(`Erro ${res.status} ao carregar ${path}`)
  }
  return (await res.json()) as T
}

export function fetchLobby(): Promise<LobbyData> {
  return getJSON<LobbyData>('lobby.json')
}

export function fetchPlayer(nickname: string): Promise<PlayerData> {
  return getJSON<PlayerData>(`players/${encodeURIComponent(nickname.toLowerCase())}.json`)
}
