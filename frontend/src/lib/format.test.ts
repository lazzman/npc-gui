import { describe, expect, it } from 'vitest'
import {
  compareSemver,
  formatBytes,
  formatDuration,
  formatEta,
  formatPercent,
  formatSpeed,
  hostOnly,
  isValidSha256,
  levelLabel,
  levelRank,
  stateLabel,
} from './format'

describe('format helpers', () => {
  it('formats durations', () => {
    expect(formatDuration(0)).toBe('--')
    expect(formatDuration(1000, 1000 + 65_000)).toBe('01:05')
    expect(formatDuration(1000, 1000 + 3_725_000)).toBe('01:02:05')
  })

  it('formats bytes, percentages, speeds, and ETA', () => {
    expect(formatBytes(0)).toBe('0 B')
    expect(formatBytes(1536)).toBe('1.5 KB')
    expect(formatBytes(18_700_000)).toMatch(/MB/)
    expect(formatPercent(47.2)).toBe('47%')
    expect(formatPercent(100)).toBe('100%')
    expect(formatSpeed(0)).toBe('')
    expect(formatSpeed(2_621_440)).toBe('2.5 MB/s')
    expect(formatEta(5_000_000, 15_000_000, 2_500_000)).toBe('剩余 4 秒')
    expect(formatEta(0, 125_000_000, 1_000_000)).toBe('剩余 2 分 5 秒')
    expect(formatEta(10_000_000, 10_000_000, 1_000_000)).toBe('即将完成')
  })

  it('extracts hosts', () => {
    expect(hostOnly('nps.example.com:8024')).toBe('nps.example.com')
    expect(hostOnly('nps.example.com:8024@sni.example.com')).toBe('nps.example.com')
  })

  it('maps levels and states', () => {
    expect(levelLabel('warn')).toBe('WRN')
    expect(levelRank('error')).toBeGreaterThan(levelRank('info'))
    expect(stateLabel('online')).toBe('在线')
    expect(stateLabel('reconnecting')).toBe('重连中')
  })

  it('compares semver with BigInt precision and validates sha256', () => {
    expect(compareSemver('1.0.9007199254740993', '1.0.9007199254740992')).toBe(1)
    expect(compareSemver('v0.1.3', '0.1.2')).toBe(1)
    expect(compareSemver('0.1.2-dev', '0.1.2')).toBe(0)
    expect(isValidSha256('sha256:' + 'a'.repeat(64))).toBe(true)
    expect(isValidSha256('not-hex')).toBe(false)
  })
})
