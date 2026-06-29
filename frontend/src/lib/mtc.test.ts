import { describe, it, expect } from 'vitest'
import { normalizeMTCAssessment } from './mtc'
import { MTCAssessment } from '../types'

describe('normalizeMTCAssessment', () => {
  it('fills missing arrays with empty defaults', () => {
    const raw = {
      summary: 'Test',
      overall_accuracy: 80,
    } as MTCAssessment
    const out = normalizeMTCAssessment(raw)
    expect(out.weak_facts).toEqual([])
    expect(out.strong_facts).toEqual([])
    expect(out.patterns).toEqual([])
    expect(out.practice_plan).toEqual([])
    expect(out.recommendations).toEqual([])
    expect(out.summary).toBe('Test')
  })

  it('preserves existing arrays', () => {
    const raw: MTCAssessment = {
      summary: 'OK',
      overall_accuracy: 90,
      weak_facts: [{ factor_a: 6, factor_b: 7, attempts: 2, correct: 0, accuracy: 0 }],
      strong_facts: [],
      patterns: [],
      practice_plan: [],
      recommendations: ['Keep practising'],
    }
    const out = normalizeMTCAssessment(raw)
    expect(out.weak_facts).toHaveLength(1)
    expect(out.recommendations).toEqual(['Keep practising'])
  })
})
