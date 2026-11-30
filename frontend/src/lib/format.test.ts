import { describe, expect, it } from 'vitest'
import {
  formatDay,
  formatLisbonDateTime,
  formatLisbonShort,
  formatMatchDate,
  formatWeek,
  mapName,
  thousands,
} from './format'

describe('formatWeek', () => {
  const tests = [
    { start: '2026-11-23', end: '2026-11-29', want: '23 – 29 nov' },
    { start: '2026-10-26', end: '2026-11-01', want: '26 out – 1 nov' },
    { start: '2026-12-28', end: '2027-01-03', want: '28 dez – 3 jan' },
  ]
  for (const tt of tests) {
    it(`${tt.start} a ${tt.end}`, () => {
      expect(formatWeek(tt.start, tt.end)).toBe(tt.want)
    })
  }
})

describe('formatDay', () => {
  it('formata o dia sem fuso horário', () => {
    expect(formatDay('2026-01-01')).toBe('1 jan')
  })
  it('rejeita datas inválidas', () => {
    expect(() => formatDay('ontem')).toThrow('data inválida')
  })
})

describe('formatLisbonDateTime', () => {
  const tests = [
    { name: 'inverno (UTC+0)', iso: '2026-11-29T23:59:00Z', want: 'domingo, 29 nov, 23:59' },
    { name: 'verão (UTC+1)', iso: '2026-06-28T22:59:00Z', want: 'domingo, 28 jun, 23:59' },
    { name: 'dia com um dígito', iso: '2026-12-06T23:59:00Z', want: 'domingo, 6 dez, 23:59' },
  ]
  for (const tt of tests) {
    it(tt.name, () => {
      expect(formatLisbonDateTime(tt.iso)).toBe(tt.want)
    })
  }
})

describe('formatMatchDate', () => {
  it('dia da semana abreviado e hora de Lisboa', () => {
    expect(formatMatchDate('2026-11-26T21:17:00Z')).toEqual({ day: 'qui., 26 nov', time: '21:17' })
    expect(formatMatchDate('2026-07-05T22:30:00Z')).toEqual({ day: 'dom., 5 jul', time: '23:30' })
  })
})

describe('formatLisbonShort', () => {
  it('omite o dia da semana', () => {
    expect(formatLisbonShort('2026-12-02T14:07:00Z')).toBe('2 dez, 14:07')
  })
})

describe('mapName e thousands', () => {
  it('tira o prefixo de_', () => {
    expect(mapName('de_mirage')).toBe('Mirage')
    expect(mapName('cs_office')).toBe('Cs_office')
  })
  it('separa milhares com espaço', () => {
    expect(thousands(1780)).toBe('1 780')
    expect(thousands(412)).toBe('412')
    expect(thousands(1234567)).toBe('1 234 567')
  })
})
