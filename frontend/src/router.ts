import { createRouter, createWebHashHistory, type RouterHistory } from 'vue-router'
import LobbyView from './views/LobbyView.vue'
import PlayerView from './views/PlayerView.vue'

export const routes = [
  { path: '/', name: 'lobby', component: LobbyView },
  { path: '/jogador/:nickname', name: 'player', component: PlayerView, props: true },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

// Histórico por hash (/#/jogador/NEYL): o GitHub Pages não reescreve rotas
// para o index.html, e assim um refresh numa página interna não dá 404.
export function createAppRouter(history: RouterHistory = createWebHashHistory()) {
  return createRouter({
    history,
    routes,
    scrollBehavior: () => ({ top: 0 }),
  })
}
