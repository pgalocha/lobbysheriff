<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NotFoundError, fetchPlayer } from '../api'
import SampleNotice from '../components/SampleNotice.vue'
import { fixed, formatDay, formatMatchDate, formatWeek, mapName, thousands } from '../lib/format'
import type { MetricKey, PeriodStats, PlayerData } from '../types'

const props = defineProps<{ nickname: string }>()

const data = ref<PlayerData | null>(null)
const notFound = ref(false)
const error = ref<string | null>(null)
const period = ref<'week' | 'lifetime'>('week')

watch(
  () => props.nickname,
  async (nickname) => {
    data.value = null
    notFound.value = false
    error.value = null
    try {
      data.value = await fetchPlayer(nickname)
    } catch (e) {
      if (e instanceof NotFoundError) notFound.value = true
      else error.value = e instanceof Error ? e.message : String(e)
    }
  },
  { immediate: true },
)

const metricLabels: Record<MetricKey, string> = {
  kd_ratio: 'K/D',
  adr: 'ADR',
  headshot_pct: 'HS%',
  win_rate: 'Vitórias',
  mvps_per_match: 'MVPs',
}

function metricValue(metric: MetricKey, v: number): string {
  switch (metric) {
    case 'kd_ratio':
      return fixed(v)
    case 'adr':
    case 'mvps_per_match':
      return fixed(v, 1)
    default:
      return `${v}%`
  }
}

const metrics = computed(() => {
  const d = data.value
  if (!d) return []
  const s: PeriodStats = period.value === 'week' ? d.week : d.lifetime
  const week = period.value === 'week'
  return [
    { label: 'K/D', value: fixed(s.kd_ratio), sub: week ? `${s.matches} partidas` : 'média lifetime' },
    { label: 'ADR', value: fixed(s.adr, 1), sub: 'dano médio por ronda' },
    { label: 'HS%', value: `${s.headshot_pct}%`, sub: 'kills com headshot' },
    {
      label: 'Vitórias',
      value: week ? `${d.week.wins} / ${s.matches}` : `${s.win_rate}%`,
      sub: week ? `${s.win_rate}% de vitórias` : `${thousands(s.matches)} partidas`,
    },
    s.mvps_per_match === null
      ? { label: 'MVPs', value: '—', sub: 'a FACEIT não dá MVPs no lifetime' }
      : { label: 'MVPs', value: fixed(s.mvps_per_match, 1), sub: 'por partida' },
  ]
})

const recent = computed(() => (data.value?.matches ?? []).slice(0, 5))

const matchDate = formatMatchDate

/** Cor do rating: verde a partir de 1.2, vermelho abaixo de 0.9. */
function ratingClass(r: number): string {
  if (r >= 1.2) return 'rating-good'
  if (r < 0.9) return 'rating-bad'
  return 'rating-ok'
}

// Gráfico do Elo: escala vertical ajustada ao mínimo e máximo do período.
const chart = computed(() => {
  const h = data.value?.elo_history ?? []
  if (h.length < 2) return null
  const W = 520
  const H = 180
  const pad = 16
  const elos = h.map((p) => p.elo)
  const min = Math.min(...elos)
  const max = Math.max(...elos)
  const span = Math.max(max - min, 1)
  const x = (i: number) => pad + (i * (W - 2 * pad)) / (h.length - 1)
  const y = (v: number) => H - pad - ((v - min) * (H - 2 * pad)) / span
  const points = h.map((p, i) => `${x(i).toFixed(1)},${y(p.elo).toFixed(1)}`).join(' ')
  const first = h[0]!
  const last = h[h.length - 1]!
  return {
    W,
    H,
    points,
    lastX: x(h.length - 1),
    lastY: y(last.elo),
    min,
    max,
    first,
    last,
    middle: h[Math.floor(h.length / 2)]!,
  }
})
</script>

<template>
  <div v-if="error" class="container state-message" role="alert">
    Não foi possível carregar o perfil. {{ error }}
  </div>
  <div v-else-if="notFound" class="container state-message">
    <p>Ainda não há perfil de <strong>{{ nickname }}</strong> nesta versão de exemplo.</p>
    <RouterLink to="/">← Voltar ao lobby</RouterLink>
  </div>
  <div v-else-if="!data" class="container state-message">A carregar o perfil…</div>

  <div v-else class="container page">
    <SampleNotice v-if="data.sample" />

    <section class="card profile">
      <img
        v-if="data.player.avatar"
        :src="data.player.avatar"
        alt=""
        class="avatar"
        width="96"
        height="96"
        referrerpolicy="no-referrer"
      />
      <div v-else class="avatar num" aria-hidden="true">
        {{ data.player.nickname.slice(0, 2).toUpperCase() }}
      </div>
      <div class="profile-text">
        <div class="profile-name-row">
          <h1 class="profile-name">{{ data.player.nickname }}</h1>
          <span class="chip">{{ data.player.country.toUpperCase() }}</span>
        </div>
        <p class="muted">CS2 · {{ data.player.region }}</p>
        <a :href="data.player.faceit_url" class="faceit-link" rel="noopener" target="_blank">
          Ver perfil na FACEIT →
        </a>
      </div>
      <div class="profile-stats">
        <div class="stat-box">
          <div class="muted small">Nível</div>
          <div class="level-row">
            <span class="level">{{ data.player.skill_level }}</span>
            <span class="muted small">de 10</span>
          </div>
        </div>
        <div class="stat-box">
          <div class="muted small">Elo FACEIT</div>
          <div class="num elo">{{ thousands(data.player.elo) }}</div>
          <div :class="['small', data.player.elo_week_change >= 0 ? 'up' : 'down']">
            {{ data.player.elo_week_change >= 0 ? '+' : '' }}{{ data.player.elo_week_change }} esta
            semana
          </div>
        </div>
      </div>
    </section>

    <section class="block">
      <div class="block-head">
        <h2 class="section-title">Métricas do Sheriff</h2>
        <div role="group" aria-label="Período" class="tabs">
          <button
            type="button"
            :class="['tab', { active: period === 'week' }]"
            :aria-pressed="period === 'week'"
            @click="period = 'week'"
          >
            Esta semana
          </button>
          <button
            type="button"
            :class="['tab', { active: period === 'lifetime' }]"
            :aria-pressed="period === 'lifetime'"
            @click="period = 'lifetime'"
          >
            Lifetime
          </button>
        </div>
      </div>
      <div class="metric-grid">
        <div v-for="m in metrics" :key="m.label" class="card metric">
          <div class="muted small">{{ m.label }}</div>
          <div class="num metric-value">{{ m.value }}</div>
          <div class="muted small">{{ m.sub }}</div>
        </div>
      </div>
      <p class="muted small">
        <template v-if="period === 'week'">
          Semana de {{ formatWeek(data.week.start, data.week.end) }} · partidas BO1 de matchmaking.
        </template>
        <template v-else>Valores lifetime da FACEIT.</template>
      </p>
    </section>

    <div class="columns">
      <section class="card half">
        <div class="half-head">
          <div>
            <h2 class="section-title">Pontuação da semana</h2>
            <p class="muted small">
              <RouterLink to="/">{{ data.lobby.name }}</RouterLink>
              <template v-if="data.lobby.position">
                · {{ data.lobby.position }}.º de {{ data.lobby.players }}
              </template>
            </p>
          </div>
          <div class="score-box">
            <div class="num score">{{ data.week.score === null ? '—' : fixed(data.week.score, 1) }}</div>
            <div class="muted small">de 100</div>
          </div>
        </div>
        <div v-for="b in data.week.breakdown" :key="b.metric" class="bar-row">
          <div class="bar-label">
            <span>{{ metricLabels[b.metric] }}</span>
            <span class="muted">{{ metricValue(b.metric, b.value) }} · {{ b.pct_of_best }}% do melhor</span>
          </div>
          <div
            class="bar"
            role="meter"
            :aria-label="`${metricLabels[b.metric]}: ${b.pct_of_best}% do melhor do lobby`"
            :aria-valuenow="b.pct_of_best"
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <div class="bar-fill" :style="{ width: `${b.pct_of_best}%` }"></div>
          </div>
        </div>
        <p class="note small">
          Pesos por definir: por agora as cinco métricas contam por igual. Só entram partidas BO1.
        </p>
      </section>

      <section class="card half">
        <div class="half-head">
          <div>
            <h2 class="section-title">Evolução do Elo</h2>
            <p class="muted small">Últimos 30 dias</p>
          </div>
          <ol class="recent" aria-label="Resultados recentes">
            <li
              v-for="m in recent"
              :key="m.finished_at"
              :class="m.won ? 'recent-win' : 'recent-loss'"
              :title="m.won ? 'Vitória' : 'Derrota'"
            >
              {{ m.won ? 'V' : 'D' }}
            </li>
          </ol>
        </div>
        <svg
          v-if="chart"
          :viewBox="`0 0 ${chart.W} ${chart.H}`"
          class="chart"
          role="img"
          :aria-label="`Elo de ${thousands(chart.first.elo)} a ${thousands(chart.last.elo)} entre ${formatDay(chart.first.date)} e ${formatDay(chart.last.date)}`"
        >
          <line :x1="0" :x2="chart.W" :y1="16" :y2="16" class="grid" />
          <line :x1="0" :x2="chart.W" :y1="chart.H / 2" :y2="chart.H / 2" class="grid" />
          <line :x1="0" :x2="chart.W" :y1="chart.H - 16" :y2="chart.H - 16" class="grid" />
          <polyline :points="chart.points" class="line" />
          <circle :cx="chart.lastX" :cy="chart.lastY" r="5" class="dot" />
          <text x="0" y="12" class="axis">{{ thousands(chart.max) }}</text>
          <text x="0" :y="chart.H - 2" class="axis">{{ thousands(chart.min) }}</text>
        </svg>
        <div v-if="chart" class="chart-dates muted">
          <span>{{ formatDay(chart.first.date) }}</span>
          <span>{{ formatDay(chart.middle.date) }}</span>
          <span>{{ formatDay(chart.last.date) }}</span>
        </div>
        <p v-else class="note small">
          Elo atual: {{ thousands(data.player.elo) }}. A FACEIT não dá o histórico de Elo, por isso o
          LobbySheriff guarda um valor por dia; o gráfico aparece a partir do segundo dia.
        </p>
      </section>
    </div>

    <section class="card block">
      <div class="block-head">
        <h2 class="section-title">Últimas partidas</h2>
        <span class="muted small">Só BO1 de matchmaking</span>
      </div>
      <div class="table-scroll">
        <table class="data-table">
          <thead>
            <tr>
              <th scope="col">Data</th>
              <th scope="col">Resultado</th>
              <th scope="col" class="right">
                <abbr title="Rating 1.0 da HLTV, calculado a partir de kills, mortes, rondas e multi-kills">Rating</abbr>
              </th>
              <th scope="col">K / D / A</th>
              <th scope="col" class="right">K/D</th>
              <th scope="col" class="right">ADR</th>
              <th scope="col" class="right">HS%</th>
              <th scope="col" class="right">MVPs</th>
              <th scope="col">Mapa</th>
              <th scope="col"><span class="sr-only">Partida na FACEIT</span></th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="data.matches.length === 0">
              <td colspan="10" class="muted">Sem partidas BO1 de matchmaking recentes.</td>
            </tr>
            <tr v-for="m in data.matches" :key="m.match_id" :class="m.won ? 'row-win' : 'row-loss'">
              <td>
                <div class="date-day">{{ matchDate(m.finished_at).day }}</div>
                <div class="muted small">{{ matchDate(m.finished_at).time }}</div>
              </td>
              <td>
                <span :class="m.won ? 'badge-win' : 'badge-loss'">{{ m.won ? 'V' : 'D' }}</span>
                <span class="score-line">{{ m.rounds_won }} : {{ m.rounds_lost }}</span>
              </td>
              <td class="right">
                <span :class="['rating', ratingClass(m.rating)]">{{ fixed(m.rating) }}</span>
              </td>
              <td>{{ m.kills }} / {{ m.deaths }} / {{ m.assists }}</td>
              <td class="right strong">{{ fixed(m.kd_ratio) }}</td>
              <td class="right">{{ fixed(m.adr, 1) }}</td>
              <td class="right">{{ m.headshot_pct }}%</td>
              <td class="right">{{ m.mvps }}</td>
              <td>
                <span class="map-cell">
                  <img v-if="m.map_image" :src="m.map_image" alt="" class="map-icon" width="28" height="28" loading="lazy" referrerpolicy="no-referrer" />
                  <span class="map">{{ mapName(m.map) }}</span>
                </span>
              </td>
              <td>
                <a
                  :href="m.faceit_url"
                  target="_blank"
                  rel="noopener"
                  class="match-link"
                  :aria-label="`Abrir a partida de ${mapName(m.map)} na FACEIT`"
                >
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M14 4h6v6" />
                    <path d="M10 14L20 4" />
                    <path d="M20 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h5" />
                  </svg>
                </a>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding-top: 32px;
  padding-bottom: 64px;
}
.profile {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 24px;
}
.avatar {
  width: 96px;
  height: 96px;
  flex: 0 0 auto;
  object-fit: cover;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--surface-2);
  box-shadow:
    0 0 0 2px var(--blue),
    0 0 24px rgba(47, 140, 255, 0.35);
  font-size: 34px;
}
.profile-text {
  flex: 1 1 280px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.profile-text p {
  margin: 0;
}
.profile-name-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}
.profile-name {
  font-size: clamp(32px, 6vw, 42px);
  font-weight: 800;
  line-height: 1.05;
  overflow-wrap: anywhere;
}
.chip {
  padding: 4px 10px;
  border-radius: 6px;
  background: var(--surface-2);
  color: var(--text-2);
  font-size: 13px;
  font-weight: 600;
}
.faceit-link {
  color: var(--orange);
  font-size: 14px;
  font-weight: 600;
}
.faceit-link:hover {
  color: #ffb070;
}
.profile-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.stat-box {
  min-width: 130px;
  padding: 16px 20px;
  background: var(--surface-2);
  border-radius: 12px;
}
.level-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 4px;
}
.level {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 3px solid var(--orange);
  border-radius: 50%;
  font-size: 17px;
  font-weight: 700;
}
.elo {
  font-size: 30px;
  line-height: 1.2;
}
.up {
  color: var(--win);
  font-weight: 600;
}
.down {
  color: var(--loss);
  font-weight: 600;
}

.block {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.block > p {
  margin: 0;
}
.block-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.tabs {
  display: flex;
  gap: 4px;
  padding: 4px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.tab {
  min-height: 44px;
  padding: 10px 16px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--text-2);
  font: 500 14px var(--font-body);
  cursor: pointer;
}
.tab.active {
  background: var(--blue);
  color: #06101f;
  font-weight: 700;
}
.tab:focus-visible {
  outline: 2px solid var(--link-hover);
  outline-offset: 2px;
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 16px;
}
.metric {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 20px;
}
.metric-value {
  font-size: 36px;
  line-height: 1.1;
}

.columns {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
}
.half {
  flex: 1 1 420px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.half-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}
.half-head p {
  margin: 4px 0 0;
}
.score-box {
  text-align: right;
}
.score {
  color: var(--gold);
  font-size: 42px;
  line-height: 1;
}
.bar-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.bar-label {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 4px 12px;
  font-size: 14px;
}
.bar {
  height: 8px;
  overflow: hidden;
  border-radius: 4px;
  background: var(--border);
}
.bar-fill {
  height: 100%;
  border-radius: 4px;
  background: var(--blue-light);
}
.note {
  margin: 0;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--surface-2);
  color: var(--text-2);
}
.recent {
  display: flex;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.recent li {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 700;
}
.recent-win {
  background: var(--win);
  color: var(--bg);
}
.recent-loss {
  background: var(--loss-bg);
  color: var(--loss);
  border: 1px solid var(--loss-border);
}
.chart {
  width: 100%;
  height: auto;
}
.chart .grid {
  stroke: var(--border);
  stroke-width: 1;
}
.chart .line {
  fill: none;
  stroke: var(--blue-light);
  stroke-width: 2.5;
  stroke-linejoin: round;
  stroke-linecap: round;
}
.chart .dot {
  fill: var(--blue-light);
}
.chart .axis {
  fill: var(--muted);
  font-size: 12px;
  font-family: var(--font-body);
}
.chart-dates {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
}
.map {
  font-weight: 500;
}
.row-win td:first-child {
  box-shadow: inset 3px 0 0 var(--win);
}
.row-loss td:first-child {
  box-shadow: inset 3px 0 0 var(--loss-border);
}
.date-day {
  font-weight: 600;
}
.score-line {
  margin-left: 8px;
  font-weight: 600;
}
.rating {
  display: inline-block;
  min-width: 48px;
  padding: 3px 8px;
  border-radius: 6px;
  font-weight: 700;
  text-align: center;
}
.rating-good {
  background: #12361f;
  color: #7ee2a8;
}
.rating-ok {
  background: var(--surface-2);
  color: var(--text);
}
.rating-bad {
  background: var(--loss-bg);
  color: var(--loss);
}
.map-cell {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.map-icon {
  border-radius: 6px;
  object-fit: cover;
}
.match-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  color: var(--link);
}
.match-link:hover {
  background: var(--surface-2);
  color: var(--link-hover);
}
.text-2 {
  color: var(--text-2);
}
.strong {
  font-weight: 600;
}
</style>
