import { useState, type ReactNode } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

function digitLen(n: number): number {
  if (n === 0) return 1
  return Math.floor(Math.log10(Math.abs(n))) + 1
}

export function LongDivisionModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { dividend: number; divisor: number }
  const { dividend, divisor } = config
  const answer = Math.floor(dividend / divisor)
  const remainder = dividend % divisor
  const qLen = digitLen(answer)
  const cols = Math.max(digitLen(dividend), qLen + 1)

  const [quotient, setQuotient] = useState<number[]>(Array(qLen).fill(NaN))
  const [rem, setRem] = useState('')

  const setQ = (idx: number, val: string) => {
    const v = parseInt(val.replace(/\D/g, '').slice(-1), 10)
    if (isNaN(v)) return
    const next = [...quotient]
    next[idx] = v
    setQuotient(next)
  }

  const submit = () => {
    onSubmit({ quotient, remainder: parseInt(rem, 10) || 0 }, 0)
  }

  const topDigits = dividend.toString().padStart(cols, ' ').split('')
  const cells: ReactNode[] = []
  for (let i = 0; i < cols - qLen; i++) cells.push(<span key={`g${i}`} className="lm-gap" />)
  for (let i = 0; i < qLen; i++) {
    const d = quotient[i]
    cells.push(
      <input key={i} className="lm-input" inputMode="numeric" maxLength={1}
        value={isNaN(d) ? '' : d} onChange={e => setQ(i, e.target.value)} disabled={disabled} />
    )
  }

  return (
    <div className="module-long-div" role="application" aria-label="Long division">
      <div className="lm-grid">
        <div className="lm-row lm-top">{topDigits.map((c, i) => (
          <span key={i} className={c === ' ' ? 'lm-gap' : undefined}>{c.trim()}</span>
        ))}</div>
        <div className="lm-row lm-mult"><span className="lm-op">÷</span><span>{divisor}</span></div>
        <div className="lm-divider" />
        <div className="lm-row">{cells}</div>
        {remainder > 0 && (
          <div className="ld-remainder">
            <label>Remainder <input className="input-field input-sm" inputMode="numeric" value={rem}
              onChange={e => setRem(e.target.value)} disabled={disabled} /></label>
          </div>
        )}
      </div>
      <button className="btn-primary" onClick={submit} disabled={disabled || quotient.some(isNaN)}>Check Answer</button>
    </div>
  )
}
