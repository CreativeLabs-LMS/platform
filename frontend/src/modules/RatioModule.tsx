import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function RatioModuleModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    mode: 'ratio' | 'percentage'
    total?: number
    parts?: number[]
    value?: number
    percent?: number
  }
  const [answers, setAnswers] = useState<number[]>(
    config.mode === 'ratio' ? (config.parts ?? [2, 1]).map(() => NaN) : [NaN]
  )

  const setVal = (idx: number, val: string) => {
    const v = parseFloat(val)
    if (isNaN(v)) return
    const next = [...answers]
    next[idx] = v
    setAnswers(next)
  }

  const submit = () => {
    if (config.mode === 'ratio') {
      onSubmit({ shares: answers }, 0)
    } else {
      onSubmit({ answer: answers[0] }, 0)
    }
  }

  if (config.mode === 'percentage') {
    return (
      <div className="module-ratio" role="application" aria-label="Percentage">
        <p>What is {config.percent}% of {config.value}?</p>
        <input className="input-field" type="number" value={isNaN(answers[0]) ? '' : answers[0]}
          onChange={e => setVal(0, e.target.value)} disabled={disabled} />
        <button className="btn-primary" onClick={submit} disabled={disabled || isNaN(answers[0])}>Check</button>
      </div>
    )
  }

  const parts = config.parts ?? [2, 1]
  return (
    <div className="module-ratio" role="application" aria-label="Ratio">
      <p>Share {config.total} in the ratio {parts.join(':')}</p>
      {parts.map((p, i) => (
        <label key={i}>Part {i + 1} ({p} shares)
          <input className="input-field" type="number" value={isNaN(answers[i]) ? '' : answers[i]}
            onChange={e => setVal(i, e.target.value)} disabled={disabled} />
        </label>
      ))}
      <button className="btn-primary" onClick={submit} disabled={disabled || answers.some(isNaN)}>Check</button>
    </div>
  )
}
