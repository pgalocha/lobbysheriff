// Formatação para português de Portugal. As datas da semana (AAAA-MM-DD) são
// dias de calendário e não instantes, por isso são lidas sem fuso horário.

const months = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']

function parseDay(day: string): { d: number; m: number } {
  const [, m, d] = day.split('-').map(Number)
  if (!m || !d) {
    throw new Error(`data inválida: ${day}`)
  }
  return { d, m }
}

/** "2026-11-23" → "23 nov" */
export function formatDay(day: string): string {
  const { d, m } = parseDay(day)
  return `${d} ${months[m - 1]}`
}

/** Semana: "23 – 29 nov", ou "26 out – 1 nov" quando muda de mês. */
export function formatWeek(start: string, end: string): string {
  const s = parseDay(start)
  const e = parseDay(end)
  return s.m === e.m ? `${s.d} – ${formatDay(end)}` : `${formatDay(start)} – ${formatDay(end)}`
}

/** Instante em hora de Lisboa: "domingo, 29 nov, 23:59". */
export function formatLisbonDateTime(iso: string): string {
  const parts = new Intl.DateTimeFormat('pt-PT', {
    timeZone: 'Europe/Lisbon',
    weekday: 'long',
    day: 'numeric',
    month: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(new Date(iso))
  const get = (type: string) => parts.find((p) => p.type === type)?.value ?? ''
  const month = months[Number(get('month')) - 1]
  // Number(): com o mês numérico, o pt-PT devolve o dia com zero ("02").
  return `${get('weekday')}, ${Number(get('day'))} ${month}, ${get('hour')}:${get('minute')}`
}

/** Data de uma partida em hora de Lisboa: { day: "qui., 26 nov", time: "21:17" }. */
export function formatMatchDate(iso: string): { day: string; time: string } {
  const [weekday = '', day = '', time = ''] = formatLisbonDateTime(iso).split(', ')
  return { day: `${weekday.slice(0, 3)}., ${day}`, time }
}

/** Instante em hora de Lisboa, sem dia da semana: "2 dez, 14:07". */
export function formatLisbonShort(iso: string): string {
  return formatLisbonDateTime(iso).replace(/^[^,]+, /, '')
}

/** "de_mirage" → "Mirage" */
export function mapName(map: string): string {
  const name = map.replace(/^de_/, '')
  return name.charAt(0).toUpperCase() + name.slice(1)
}

/** Número com casas decimais fixas: 1.2 → "1.20". */
export function fixed(n: number, digits = 2): string {
  return n.toFixed(digits)
}

/** Separador de milhares com espaço, como na pt-PT: 1780 → "1 780". */
export function thousands(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}
