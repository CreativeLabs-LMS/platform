import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function FractionVisualizerModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { denominator: number; targetNumerator: number }
  const { denominator } = config
  const [shaded, setShaded] = useState<Set<number>>(new Set())

  const toggle = (i: number) => {
    if (disabled) return
    setShaded(prev => {
      const next = new Set(prev)
      if (next.has(i)) next.delete(i)
      else next.add(i)
      return next
    })
  }

  const handleSubmit = () => {
    onSubmit({ numerator: shaded.size, denominator }, 0)
  }

  return (
    <div className="module-fraction-viz" role="application" aria-label="Fraction visualiser">
      <div className="frac-bar" style={{ display: 'grid', gridTemplateColumns: `repeat(${denominator}, 1fr)` }}>
        {Array.from({ length: denominator }).map((_, i) => (
          <button
            key={i}
            type="button"
            className={`frac-part ${shaded.has(i) ? 'shaded' : ''}`}
            onClick={() => toggle(i)}
            disabled={disabled}
            aria-pressed={shaded.has(i)}
            aria-label={`Part ${i + 1} of ${denominator}`}
          />
        ))}
      </div>
      <button className="btn-primary" onClick={handleSubmit} disabled={disabled}>Check Fraction</button>
    </div>
  )
}
