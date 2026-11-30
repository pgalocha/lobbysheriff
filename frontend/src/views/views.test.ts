import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import App from '../App.vue'
import { createAppRouter } from '../router'

// Os testes correm a partir de frontend/ (vitest usa a raiz do projeto).
const mockDir = resolve(process.cwd(), 'public/mock')

beforeEach(() => {
  // O jsdom não implementa scrollTo (usado pelo scrollBehavior do router).
  vi.stubGlobal('scrollTo', vi.fn())
})

// Serve os ficheiros de public/mock/ como se fosse o GitHub Pages.
function stubFetch() {
  const fetchMock = vi.fn(async (url: string) => {
    const path = url.replace(/^.*\/mock\//, '')
    try {
      const body = readFileSync(resolve(mockDir, path), 'utf8')
      return new Response(body, { status: 200, headers: { 'content-type': 'application/json' } })
    } catch {
      return new Response('não encontrado', { status: 404 })
    }
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

async function render(path: string) {
  const router = createAppRouter(createMemoryHistory())
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('LobbyView', () => {
  it('mostra o líder, o ranking ordenado e a galeria', async () => {
    stubFetch()
    const w = await render('/')

    expect(w.find('h1').text()).toBe('VILA REAL DINAMITOS')
    expect(w.find('.leader-name').text()).toBe('Deadshot7')
    expect(w.text()).toContain('6.3 pontos à frente de NEYL')

    const rows = w.findAll('#ranking tbody tr').map((r) => r.find('.nick').text())
    expect(rows).toHaveLength(15)
    expect(rows.slice(0, 3)).toEqual(['Deadshot7', 'NEYL', 'kSHARK'])
    expect(rows.at(-1)).toBe('profeceta')
    expect(w.findAll('#ranking tbody tr').at(-1)?.text()).toContain('sem mín.')

    const best = w.findAll('.best-item .best-score').map((s) => s.text())
    expect(best).toEqual(['88.1', '86.4', '85.2', '83.0', '82.6'])

    const titles = w.findAll('.title-item .title-nick').map((s) => s.text())
    expect(titles).toEqual(['kSHARK', 'Deadshot7', 'NEYL'])
  })

  it('semana sem ninguém com o mínimo e galeria vazia', async () => {
    const lobby = JSON.parse(readFileSync(resolve(mockDir, 'lobby.json'), 'utf8'))
    lobby.sample = false
    lobby.ranking = lobby.ranking.map((r: { score: number | null }) => ({ ...r, score: null }))
    lobby.sheriffs = []
    lobby.missing = ['sumiu']
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify(lobby), { headers: { 'content-type': 'application/json' } })),
    )
    const w = await render('/')

    expect(w.find('.leader-name').text()).toBe('Ainda sem líder')
    expect(w.text()).toContain('Ainda não há Sheriffs coroados')
    expect(w.find('.titles').exists()).toBe(false)
    expect(w.text()).toContain('Não encontrados na FACEIT nesta atualização: sumiu')
    expect(w.find('.sample-notice').exists()).toBe(false)
  })

  it('mostra um erro quando o lobby não carrega', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('falhou', { status: 500 })))
    const w = await render('/')
    expect(w.find('[role="alert"]').text()).toContain('Erro 500')
  })
})

describe('PlayerView', () => {
  it('mostra o perfil e troca entre semana e lifetime', async () => {
    const fetchMock = stubFetch()
    const w = await render('/jogador/NEYL')

    expect(fetchMock).toHaveBeenCalledWith(expect.stringContaining('/mock/players/neyl.json'))
    expect(w.find('h1').text()).toBe('NEYL')
    expect(w.find('.elo').text()).toBe('1 780')
    expect(w.findAll('.metric-value').map((m) => m.text())).toContain('4 / 6')

    await w.findAll('.tab')[1]!.trigger('click')
    const lifetime = w.findAll('.metric-value').map((m) => m.text())
    expect(lifetime).toContain('53%')
    expect(lifetime.at(-1)).toBe('—') // a FACEIT não dá MVPs no lifetime
    const rows = w.findAll('tbody tr')
    expect(rows).toHaveLength(8)
    expect(rows[0]!.find('.rating').text()).toBe('1.62')
    expect(rows[0]!.find('.match-link').attributes('href')).toMatch(/^https:\/\/www\.faceit\.com\/en\/cs2\/room\//)
    expect(rows[0]!.find('.date-day').text()).toBe('sex., 27 nov')
  })

  it('jogador sem perfil mostra aviso e link para o lobby', async () => {
    stubFetch()
    const w = await render('/jogador/zorgmc')
    expect(w.text()).toContain('Ainda não há perfil de zorgmc')
    expect(w.find('.state-message a').attributes('href')).toBe('/')
  })
})
