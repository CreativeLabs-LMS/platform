import { MTCAssessment } from '../types'

export function normalizeMTCAssessment(analysis: MTCAssessment): MTCAssessment {
  return {
    ...analysis,
    weak_facts: analysis.weak_facts ?? [],
    strong_facts: analysis.strong_facts ?? [],
    patterns: analysis.patterns ?? [],
    practice_plan: analysis.practice_plan ?? [],
    recommendations: analysis.recommendations ?? [],
  }
}
