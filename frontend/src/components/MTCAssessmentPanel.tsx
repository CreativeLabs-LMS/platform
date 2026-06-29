import './MTCAssessmentPanel.css'
import { MTCAssessment } from '../types'

interface Props {
  analysis: MTCAssessment
  title?: string
}

export function MTCAssessmentPanel({ analysis, title = 'Smart Assessment' }: Props) {
  const patterns = analysis.patterns ?? []
  const weakFacts = analysis.weak_facts ?? []
  const practicePlan = analysis.practice_plan ?? []
  const recommendations = analysis.recommendations ?? []

  return (
    <section className="mtc-assessment card">
      <h2>{title}</h2>
      <p className="mtc-assessment-summary">{analysis.summary}</p>
      <p className="mtc-assessment-overall">
        Overall accuracy: <strong>{(analysis.overall_accuracy ?? 0).toFixed(0)}%</strong>
      </p>

      {patterns.length > 0 && (
        <div className="mtc-assessment-block">
          <h3>Patterns detected</h3>
          <ul>
            {patterns.map((p, i) => (
              <li key={i} className={`pattern-${p.severity}`}>{p.description}</li>
            ))}
          </ul>
        </div>
      )}

      {weakFacts.length > 0 && (
        <div className="mtc-assessment-block">
          <h3>Facts to practise</h3>
          <div className="weak-facts-chips">
            {weakFacts.slice(0, 12).map(f => (
              <span key={`${f.factor_a}-${f.factor_b}`} className="weak-fact-chip">
                {f.factor_a}×{f.factor_b} <em>{f.accuracy.toFixed(0)}%</em>
              </span>
            ))}
          </div>
        </div>
      )}

      {practicePlan.length > 0 && (
        <div className="mtc-assessment-block">
          <h3>Recommended practice plan</h3>
          <ol className="practice-plan-list">
            {practicePlan.map((t, i) => (
              <li key={i}>
                <strong>{t.label}</strong> — {t.reason}
              </li>
            ))}
          </ol>
        </div>
      )}

      {recommendations.length > 0 && (
        <div className="mtc-assessment-block">
          <h3>Recommendations</h3>
          <ul className="recommendations-list">
            {recommendations.map((r, i) => (
              <li key={i}>{r}</li>
            ))}
          </ul>
        </div>
      )}
    </section>
  )
}
