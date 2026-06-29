import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

const ROWS = [
  { denom: 1,  segments: 1  },
  { denom: 2,  segments: 2  },
  { denom: 3,  segments: 3  },
  { denom: 4,  segments: 4  },
  { denom: 5,  segments: 5  },
  { denom: 6,  segments: 6  },
  { denom: 8,  segments: 8  },
  { denom: 10, segments: 10 },
  { denom: 12, segments: 12 },
]

type FracEntry = { num: string; den: string }
type FeedbackState = 'correct' | 'incorrect' | null

function FractionInput({
  value,
  onChange,
  disabled,
  feedback,
  index,
}: {
  value: FracEntry
  onChange: (v: FracEntry) => void
  disabled: boolean
  feedback: FeedbackState
  index: number
}) {
  return (
    <div
      className={`frac-input-group${feedback === 'correct' ? ' frac-correct' : feedback === 'incorrect' ? ' frac-incorrect' : ''}`}
      aria-label={`Fraction ${index + 1}`}
    >
      <input
        className="frac-field frac-numerator"
        inputMode="numeric"
        placeholder="?"
        value={value.num}
        onChange={e => onChange({ ...value, num: e.target.value })}
        disabled={disabled}
        aria-label={`Fraction ${index + 1} numerator`}
      />
      <div className="frac-bar-line" aria-hidden="true" />
      <input
        className="frac-field frac-denominator"
        inputMode="numeric"
        placeholder="?"
        value={value.den}
        onChange={e => onChange({ ...value, den: e.target.value })}
        disabled={disabled}
        aria-label={`Fraction ${index + 1} denominator`}
      />
    </div>
  )
}

export function FractionWallModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { targetFraction: number }
  const target = config.targetFraction
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [phase, setPhase] = useState<'select' | 'type'>('select')
  const [typed, setTyped] = useState<FracEntry[]>([
    { num: '', den: '' },
    { num: '', den: '' },
    { num: '', den: '' },
  ])
  const [feedback, setFeedback] = useState<FeedbackState[]>([null, null, null])
  const [localError, setLocalError] = useState('')
  const [feedbackShown, setFeedbackShown] = useState(false)

  // Derive active row purely from selection state — prevents multi-row selection
  const rowsWithSelections = new Set([...selected].map(k => Number(k.split('-')[0])))
  const activeRow = rowsWithSelections.size === 1 ? [...rowsWithSelections][0] : null

  const toggle = (row: number, seg: number) => {
    if (disabled) return
    // Block clicks on locked rows
    if (rowsWithSelections.size > 0 && !rowsWithSelections.has(row)) return
    setLocalError('')
    const key = `${row}-${seg}`
    setSelected(prev => {
      const next = new Set(prev)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      return next
    })
  }

  const getValue = (row: number) => 1 / ROWS[row].denom

  const handleCheckSelect = () => {
    const values = [...selected].map(k => {
      const [r] = k.split('-').map(Number)
      return getValue(r)
    })
    const sum = values.reduce((a, b) => a + b, 0)
    if (Math.abs(sum - target) < 0.001 && selected.size > 0) {
      setLocalError('')
      setPhase('type')
      return
    }
    const rows = new Set([...selected].map(k => Number(k.split('-')[0])))
    onSubmit({ selected: values, rows: [...rows] }, 0)
  }

  const handleTypeSubmit = () => {
    const filled = typed.filter(t => t.num.trim() && t.den.trim())
    if (filled.length < 3) {
      setLocalError('Please fill in all three fractions.')
      return
    }
    const parsedFeedback: FeedbackState[] = typed.map(t => {
      const num = parseFloat(t.num)
      const den = parseFloat(t.den)
      if (isNaN(num) || isNaN(den) || den === 0) return 'incorrect'
      return Math.abs(num / den - target) < 0.001 ? 'correct' : 'incorrect'
    })
    setFeedback(parsedFeedback)
    setFeedbackShown(true)
    setLocalError('')
    onSubmit({ typed: filled.map(f => `${f.num}/${f.den}`) }, 0)
  }

  const targetLabel = target === 0.5 ? '½' : String(target)

  if (phase === 'type') {
    return (
      <div className="module-fraction-wall">
        <p className="frac-type-prompt">
          Write three different fractions equal to <strong>{targetLabel}</strong>
        </p>
        <div className="frac-inputs-row">
          {[0, 1, 2].map(i => (
            <FractionInput
              key={i}
              index={i}
              value={typed[i]}
              feedback={feedbackShown ? feedback[i] : null}
              disabled={!!disabled}
              onChange={v => {
                const next = [...typed]
                next[i] = v
                setTyped(next)
                setLocalError('')
                if (feedbackShown) {
                  setFeedback([null, null, null])
                  setFeedbackShown(false)
                }
              }}
            />
          ))}
        </div>
        {localError && <p className="fw-error" role="alert">{localError}</p>}
        <button className="btn-primary module-action-btn" onClick={handleTypeSubmit} disabled={disabled}>
          Submit
        </button>
      </div>
    )
  }

  return (
    <div className="module-fraction-wall" role="application" aria-label="Fraction wall">
      <div className="fraction-wall">
        {ROWS.map((row, ri) => {
          const isLocked = activeRow !== null && activeRow !== ri
          return (
            <div
              key={row.denom}
              className={`fw-row${isLocked ? ' fw-row-locked' : ''}`}
            >
              {Array.from({ length: row.segments }).map((_, si) => {
                const key = `${ri}-${si}`
                const isSelected = selected.has(key)
                return (
                  <button
                    key={si}
                    type="button"
                    className={`fw-tile${isSelected ? ' selected' : ''}`}
                    onClick={() => toggle(ri, si)}
                    disabled={disabled || isLocked}
                    aria-pressed={isSelected}
                    aria-label={`${row.denom === 1 ? '1 whole' : `1/${row.denom}`} segment ${si + 1}`}
                  />
                )
              })}
            </div>
          )
        })}
      </div>
      {localError && <p className="fw-error" role="alert">{localError}</p>}
      <button className="btn-primary module-action-btn" onClick={handleCheckSelect} disabled={disabled || selected.size === 0}>
        Check Answer
      </button>
    </div>
  )
}
