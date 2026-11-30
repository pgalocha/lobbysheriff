<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchLobby } from '../api'
import CrownIcon from '../components/CrownIcon.vue'
import SampleNotice from '../components/SampleNotice.vue'
import { fixed, formatLisbonDateTime, formatLisbonShort, formatWeek } from '../lib/format'
import { rankPlayers, topScores, topTitles } from '../lib/sheriff'
import type { LobbyData } from '../types'

const data = ref<LobbyData | null>(null)
const error = ref<string | null>(null)
const logo = `${import.meta.env.BASE_URL}logo-192.webp`

onMounted(async () => {
  try {
    data.value = await fetchLobby()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})

const ranking = computed(() => (data.value ? rankPlayers(data.value.ranking) : []))
const leader = computed(() => ranking.value.find((r) => r.position === 1) ?? null)
const runnerUp = computed(() => ranking.value.find((r) => r.position === 2) ?? null)
const best = computed(() => (data.value ? topScores(data.value.sheriffs, 5) : []))
const titles = computed(() => (data.value ? topTitles(data.value.sheriffs, 3) : []))
const leaderStats = computed(() => {
  const l = leader.value
  if (!l) return []
  return [
    { label: 'K/D', value: fixed(l.kd_ratio) },
    { label: 'ADR', value: fixed(l.adr, 1) },
    { label: 'HS%', value: `${l.headshot_pct}%` },
    { label: 'Vitórias', value: `${l.wins}/${l.matches}` },
    { label: 'MVPs', value: fixed(l.mvps_per_match, 1) },
  ]
})
</script>

<template>
  <div v-if="error" class="container state-message" role="alert">
    Não foi possível carregar o lobby. {{ error }}
  </div>
  <div v-else-if="!data" class="container state-message">A carregar o lobby…</div>

  <div v-else class="container page">
    <SampleNotice v-if="data.sample" />

    <section class="hero">
      <img :src="logo" alt="Logótipo LobbySheriff" class="hero-logo" width="112" height="112" />
      <div class="hero-text">
        <span class="eyebrow">Lobby</span>
        <h1 class="hero-title">{{ data.lobby.name }}</h1>
        <p class="muted">
          {{ data.ranking.length }} jogadores · CS2 · só partidas BO1 de matchmaking
        </p>
        <p class="muted small">Atualizado a {{ formatLisbonShort(data.generated_at) }} (de hora a hora)</p>
      </div>
      <div class="hero-stats">
        <div class="stat-box">
          <div class="muted small">Partidas esta semana</div>
          <div class="num stat-value">{{ data.week.matches }}</div>
        </div>
        <div class="stat-box">
          <div class="muted small">Semana</div>
          <div class="num stat-value">{{ formatWeek(data.week.start, data.week.end) }}</div>
        </div>
      </div>
    </section>

    <section v-if="leader" class="leader" aria-labelledby="leader-title">
      <div class="leader-crown"><CrownIcon :size="58" /></div>
      <div class="leader-text">
        <span id="leader-title" class="leader-eyebrow">Líder da semana · ainda não coroado</span>
        <h2 class="leader-name">
          <RouterLink :to="`/jogador/${leader.nickname}`">{{ leader.nickname }}</RouterLink>
        </h2>
        <p class="leader-line">
          {{ fixed(leader.score ?? 0, 1) }} pontos · {{ leader.matches }} partidas
          <template v-if="runnerUp">
            · {{ fixed((leader.score ?? 0) - (runnerUp.score ?? 0), 1) }} pontos à frente de
            {{ runnerUp.nickname }}
          </template>
        </p>
        <p class="muted small">
          A coroação é no {{ formatLisbonDateTime(data.week.crowning_at) }}. O cron fecha a semana e
          grava o vencedor na galeria com a pontuação final.
        </p>
      </div>
      <dl class="leader-stats">
        <div v-for="s in leaderStats" :key="s.label" class="leader-stat">
          <dt class="muted small">{{ s.label }}</dt>
          <dd class="num">{{ s.value }}</dd>
        </div>
      </dl>
    </section>
    <section v-else class="leader leader-empty" aria-labelledby="leader-title">
      <div class="leader-crown"><CrownIcon :size="58" /></div>
      <div class="leader-text">
        <span id="leader-title" class="leader-eyebrow">Líder da semana</span>
        <h2 class="leader-name">Ainda sem líder</h2>
        <p class="leader-line">
          Ninguém tem ainda {{ data.rules.min_matches }} partidas BO1 esta semana. A coroação é no
          {{ formatLisbonDateTime(data.week.crowning_at) }}.
        </p>
      </div>
    </section>

    <p v-if="data.missing?.length" class="muted small missing" role="note">
      Não encontrados na FACEIT nesta atualização: {{ data.missing.join(', ') }}. Mudaram de nick?
    </p>

    <div class="columns">
      <section id="ranking" class="card ranking">
        <div class="card-head">
          <h2 class="section-title">Ranking da semana</h2>
          <span class="muted small">
            Mínimo de {{ data.rules.min_matches }} partidas para pontuar
          </span>
        </div>
        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th scope="col">#</th>
                <th scope="col">Jogador</th>
                <th scope="col" class="right">Partidas</th>
                <th scope="col" class="right">K/D</th>
                <th scope="col" class="right">ADR</th>
                <th scope="col" class="right">HS%</th>
                <th scope="col" class="right">Vitórias</th>
                <th scope="col" class="right">MVPs</th>
                <th scope="col" class="right">Pontos</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in ranking" :key="p.nickname" :class="{ unranked: p.position === null }">
                <td class="pos">{{ p.position ?? '—' }}</td>
                <td class="nick">
                  <RouterLink :to="`/jogador/${p.nickname}`">{{ p.nickname }}</RouterLink>
                </td>
                <td class="right">{{ p.matches }}</td>
                <td class="right">{{ fixed(p.kd_ratio) }}</td>
                <td class="right">{{ fixed(p.adr, 1) }}</td>
                <td class="right">{{ p.headshot_pct }}%</td>
                <td class="right">{{ p.wins }}/{{ p.matches }}</td>
                <td class="right">{{ fixed(p.mvps_per_match, 1) }}</td>
                <td class="right">
                  <span v-if="p.score === null" class="muted small">sem mín.</span>
                  <span v-else :class="p.position === 1 ? 'score-first' : 'score'">
                    {{ fixed(p.score, 1) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="muted small">
          Pontuação de 0 a 100. Cada métrica é comparada com o melhor do lobby nessa semana. Pesos
          por definir: por agora contam todas por igual.
        </p>
      </section>

      <aside id="sheriffs" class="card gallery" aria-labelledby="gallery-title">
        <div>
          <h2 id="gallery-title" class="section-title">Galeria de Sheriffs</h2>
          <p class="muted small">Top 5 das melhores pontuações de sempre</p>
        </div>
        <p v-if="best.length === 0" class="muted small">Ainda não há Sheriffs coroados.</p>
        <ol class="best-list">
          <li v-for="(w, i) in best" :key="w.week_start" class="best-item">
            <span :class="['rank', { 'rank-first': i === 0 }]">{{ i + 1 }}</span>
            <div class="best-text">
              <div class="best-nick">{{ w.nickname }}</div>
              <div class="muted small">
                {{ formatWeek(w.week_start, w.week_end) }} · {{ w.matches }} partidas
              </div>
            </div>
            <div class="num best-score">{{ fixed(w.score, 1) }}</div>
          </li>
        </ol>
        <div v-if="titles.length" class="titles">
          <h3 class="muted small titles-title">Mais títulos · top 3</h3>
          <ol class="titles-list">
            <li v-for="(t, i) in titles" :key="t.nickname" class="title-item">
              <span class="muted title-rank">{{ i + 1 }}</span>
              <CrownIcon :size="18" class="gold" />
              <span class="title-nick">{{ t.nickname }}</span>
              <span class="title-count">{{ t.titles }} {{ t.titles === 1 ? 'título' : 'títulos' }}</span>
            </li>
          </ol>
        </div>
      </aside>
    </div>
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
.hero {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 24px;
}
.hero-logo {
  border-radius: 50%;
  box-shadow:
    0 0 0 2px var(--blue),
    0 0 32px rgba(47, 140, 255, 0.45);
}
.hero-text {
  flex: 1 1 320px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.hero-text p {
  margin: 0;
}
.eyebrow {
  color: var(--link);
  font-family: var(--font-display);
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 2px;
  text-transform: uppercase;
}
.hero-title {
  font-size: clamp(30px, 6vw, 46px);
  font-weight: 800;
  line-height: 1.05;
  letter-spacing: 0.5px;
  overflow-wrap: anywhere;
}
.hero-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.stat-box {
  padding: 12px 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
}
.stat-value {
  font-size: 28px;
}

.leader {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 24px 28px;
  padding: 24px;
  background: var(--surface-glow);
  border: 1px solid var(--blue);
  border-radius: 18px;
  box-shadow: 0 0 36px rgba(47, 140, 255, 0.22);
}
.leader-empty {
  border-color: var(--border);
  box-shadow: none;
}
.missing {
  margin: 0;
}
.leader-crown {
  width: 112px;
  height: 112px;
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 3px solid var(--gold);
  border-radius: 50%;
  background: var(--surface-2);
  color: var(--gold);
}
.leader-text {
  flex: 1 1 320px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.leader-text p {
  margin: 0;
}
.leader-eyebrow {
  color: var(--gold);
  font-family: var(--font-display);
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 1.5px;
  text-transform: uppercase;
}
.leader-name {
  font-size: clamp(32px, 6vw, 44px);
  font-weight: 800;
  line-height: 1.05;
}
.leader-name a {
  color: var(--text);
  text-decoration: none;
}
.leader-name a:hover {
  color: var(--link-hover);
}
.leader-line {
  color: var(--text-soft);
}
.leader-stats {
  flex: 1 1 400px;
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 10px;
  margin: 0;
}
.leader-stat {
  padding: 12px 8px;
  background: var(--surface-2);
  border-radius: 10px;
  text-align: center;
}
.leader-stat dd {
  margin: 0;
  font-size: 22px;
}

.columns {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 24px;
}
.ranking {
  flex: 999 1 640px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.ranking > p {
  margin: 0;
}
.card-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}
.pos {
  width: 40px;
  color: var(--text-2);
  font-weight: 700;
}
.nick {
  font-weight: 600;
}
.nick a {
  color: var(--text);
  text-decoration: none;
}
.nick a:hover {
  color: var(--link-hover);
  text-decoration: underline;
}
.unranked td {
  color: var(--muted);
}
.unranked .nick a {
  color: var(--muted);
}
.score {
  font-weight: 700;
}
.score-first {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 6px;
  background: var(--gold);
  color: var(--bg);
  font-weight: 800;
}

.gallery {
  flex: 1 1 320px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.gallery p {
  margin: 4px 0 0;
}
.best-list,
.titles-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.best-list {
  gap: 10px;
}
.best-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 14px;
  background: var(--surface-2);
  border-radius: 12px;
}
.rank {
  width: 30px;
  height: 30px;
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--blue);
  border-radius: 50%;
  background: var(--surface-glow);
  color: var(--text-2);
  font-family: var(--font-display);
  font-size: 14px;
  font-weight: 800;
}
.rank-first {
  border-color: var(--gold);
  background: var(--gold);
  color: var(--bg);
}
.best-text {
  flex: 1 1 auto;
  min-width: 0;
}
.best-nick {
  font-weight: 600;
}
.best-score {
  color: var(--gold);
}
.titles {
  padding-top: 16px;
  border-top: 1px solid var(--border);
}
.titles-title {
  margin-bottom: 8px;
  font-family: var(--font-body);
  font-weight: 600;
}
.titles-list {
  gap: 8px;
}
.title-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
}
.title-rank {
  width: 20px;
  font-weight: 700;
}
.gold {
  color: var(--gold);
}
.title-nick {
  flex: 1 1 auto;
  font-weight: 600;
}
.title-count {
  color: var(--text-2);
}

@media (max-width: 560px) {
  .leader-stats {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
</style>
