import { useMemo, useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function LiveGraphModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    categories: string[]
    data: Record<string, number>
    maxY: number
  }
  const { categories, data, maxY } = config
  const [heights, setHeights] = useState<Record<string, number>>(
    Object.fromEntries(categories.map(c => [c, 0]))
  )
  const [phase, setPhase] = useState<'build' | 'interpret'>('build')
  const [answers, setAnswers] = useState<Record<string, string>>({})

  const interpretMeta = useMemo(() => {
    const catA = categories[0]
    const catB = categories[1] ?? categories[0]
    let fewest = categories[0]
    let fewestVal = data[categories[0]]
    let total = 0
    for (const c of categories) {
      total += data[c]
      if (data[c] < fewestVal) {
        fewest = c
        fewestVal = data[c]
      }
    }
    return {
      catA,
      catB,
      fewest,
      diff: Math.abs(data[catA] - data[catB]),
      total,
    }
  }, [categories, data])

  const allCorrect = categories.every(c => heights[c] === data[c])

  const adjustBar = (cat: string, delta: number) => {
    if (disabled) return
    setHeights(h => ({
      ...h,
      [cat]: Math.max(0, Math.min(maxY, (h[cat] ?? 0) + delta)),
    }))
  }

  const renderChart = (readonly: boolean) => (
    <div className={`bar-chart ${readonly ? 'readonly' : ''}`}>
      <div className="bar-y-axis">
        {Array.from({ length: maxY + 1 }, (_, i) => maxY - i).map(tick => (
          <span key={tick} className="y-tick">{tick}</span>
        ))}
      </div>
      <div className="bar-chart-area">
        {categories.map(cat => (
          <div key={cat} className="bar-col">
            {!readonly && (
              <div className="bar-controls">
                <button type="button" onClick={() => adjustBar(cat, 1)} disabled={disabled} aria-label={`Increase ${cat}`}>+</button>
                <button type="button" onClick={() => adjustBar(cat, -1)} disabled={disabled} aria-label={`Decrease ${cat}`}>−</button>
              </div>
            )}
            <span className="bar-value">{heights[cat]}</span>
            <div
              className={`bar ${heights[cat] === data[cat] ? 'correct' : ''}`}
              style={{ height: `${(heights[cat] / maxY) * 100}%` }}
              aria-label={`${cat}: ${heights[cat]}`}
            />
            <span className="bar-label">{cat}</span>
          </div>
        ))}
      </div>
    </div>
  )

  const renderDataTable = () => (
    <div className="data-table card">
      <h3>Data Table</h3>
      <table>
        <thead><tr><th>Category</th><th>Count</th></tr></thead>
        <tbody>
          {categories.map(cat => (
            <tr key={cat}><td>{cat}</td><td>{data[cat]}</td></tr>
          ))}
        </tbody>
      </table>
    </div>
  )

  if (phase === 'interpret') {
    return (
      <div className="module-live-graph">
        <div className="graph-panels">
          {renderDataTable()}
          {renderChart(true)}
        </div>
        <div className="interpret-questions">
          <label>
            How many more chose {interpretMeta.catA} than {interpretMeta.catB}?
            <input className="input-field interpret-input" type="number" value={answers.more_apple_banana ?? ''} onChange={e => setAnswers(a => ({ ...a, more_apple_banana: e.target.value }))} disabled={disabled} />
          </label>
          <label>
            How many people answered in total?
            <input className="input-field interpret-input" type="number" value={answers.total ?? ''} onChange={e => setAnswers(a => ({ ...a, total: e.target.value }))} disabled={disabled} />
          </label>
          <label>
            Which was chosen by the fewest?
            <select className="input-field interpret-input" value={answers.fewest ?? ''} onChange={e => setAnswers(a => ({ ...a, fewest: e.target.value }))} disabled={disabled}>
              <option value="">Choose...</option>
              {categories.map(c => <option key={c} value={c}>{c}</option>)}
            </select>
          </label>
        </div>
        <button className="btn-primary" onClick={() => onSubmit({
          heights,
          answers: {
            more_apple_banana: parseInt(answers.more_apple_banana ?? '0', 10),
            total: parseInt(answers.total ?? '0', 10),
            fewest: answers.fewest ?? '',
          },
        }, 0)} disabled={disabled}>
          Submit Answers
        </button>
      </div>
    )
  }

  return (
    <div className="module-live-graph" role="application" aria-label="Live graph builder">
      <div className="graph-panels">
        {renderDataTable()}
        {renderChart(false)}
      </div>
      <button className="btn-primary" onClick={() => setPhase('interpret')} disabled={disabled || !allCorrect}>
        {allCorrect ? 'Answer Questions →' : 'Match every bar to the data table'}
      </button>
    </div>
  )
}
