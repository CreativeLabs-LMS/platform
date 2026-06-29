import { useState, type ReactNode } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

function digitLen(n: number): number {
  if (n === 0) return 1
  return Math.floor(Math.log10(Math.abs(n))) + 1
}

function lmLayout(multiplicand: number, multiplier: number) {
  const ones = multiplier % 10
  const tens = Math.floor(multiplier / 10)
  const p1 = multiplicand * ones
  const p2 = multiplicand * tens * 10
  const answer = multiplicand * multiplier
  const cols = Math.max(digitLen(answer), digitLen(p1), digitLen(p2))
  return {
    cols,
    partial1Offset: cols - digitLen(p1),
    partial1Len: digitLen(p1),
    partial2Offset: cols - digitLen(p2),
    partial2Len: digitLen(p2),
    finalLen: digitLen(answer),
  }
}

function Row({
  cols,
  offset,
  length,
  values,
  onChange,
  disabled,
}: {
  cols: number
  offset: number
  length: number
  values: number[]
  onChange: (idx: number, val: string) => void
  disabled?: boolean
}) {
  const cells: ReactNode[] = []
  for (let i = 0; i < cols; i++) {
    if (i < offset) {
      cells.push(<span key={i} className="lm-gap" aria-hidden="true" />)
    } else if (i < offset + length) {
      const idx = i - offset
      const d = values[idx]
      cells.push(
        <input
          key={i}
          className="lm-input"
          inputMode="numeric"
          maxLength={1}
          value={isNaN(d) ? '' : d}
          onChange={e => onChange(idx, e.target.value)}
          disabled={disabled}
          aria-label={`Digit ${idx + 1}`}
        />
      )
    } else {
      cells.push(<span key={i} className="lm-gap" aria-hidden="true" />)
    }
  }
  return <div className="lm-row">{cells}</div>
}

export function LongMultiplicationModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { multiplicand: number; multiplier: number }
  const { multiplicand, multiplier } = config
  const { cols, partial1Offset, partial1Len, partial2Offset, partial2Len, finalLen } =
    lmLayout(multiplicand, multiplier)

  const [partial1, setPartial1] = useState<number[]>(Array(partial1Len).fill(NaN))
  const [partial2, setPartial2] = useState<number[]>(Array(partial2Len).fill(NaN))
  const [final, setFinal] = useState<number[]>(Array(finalLen).fill(NaN))

  const setArr = (arr: number[], set: (v: number[]) => void, idx: number, val: string) => {
    const v = parseInt(val.replace(/\D/g, '').slice(-1), 10)
    if (isNaN(v)) return
    const next = [...arr]
    next[idx] = v
    set(next)
  }

  const handleSubmit = () => {
    onSubmit({ partial1, partial2, final }, 0)
  }

  const topDigits = multiplicand.toString().padStart(cols, ' ').split('')

  return (
    <div className="module-long-mult" role="application" aria-label="Long multiplication">
      <div className="lm-grid">
        <div className="lm-row lm-top">
          {topDigits.map((c, i) => (
            <span key={i} className={c === ' ' ? 'lm-gap' : undefined}>{c.trim()}</span>
          ))}
        </div>
        <div className="lm-row lm-mult">
          <span className="lm-op">×</span>
          {multiplier.toString().padStart(cols - 1, ' ').split('').map((c, i) => (
            <span key={i} className={c === ' ' ? 'lm-gap' : undefined}>{c.trim()}</span>
          ))}
        </div>
        <div className="lm-divider" />
        <Row
          cols={cols}
          offset={partial1Offset}
          length={partial1Len}
          values={partial1}
          onChange={(idx, val) => setArr(partial1, setPartial1, idx, val)}
          disabled={disabled}
        />
        <Row
          cols={cols}
          offset={partial2Offset}
          length={partial2Len}
          values={partial2}
          onChange={(idx, val) => setArr(partial2, setPartial2, idx, val)}
          disabled={disabled}
        />
        <div className="lm-divider lm-divider-strong" />
        <Row
          cols={cols}
          offset={cols - finalLen}
          length={finalLen}
          values={final}
          onChange={(idx, val) => setArr(final, setFinal, idx, val)}
          disabled={disabled}
        />
      </div>
      <button className="btn-primary" onClick={handleSubmit} disabled={disabled}>Check Answer</button>
    </div>
  )
}
