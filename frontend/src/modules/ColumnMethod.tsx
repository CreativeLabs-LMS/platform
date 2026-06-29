import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

const COL_LABELS = ['Th', 'H', 'T', 'O']

export function ColumnMethodModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    operation: 'add' | 'subtract'
    operands: number[]
    columns: number
  }
  const [a, b] = config.operands
  const cols = config.columns || Math.max(
    String(a).length,
    String(b).length,
    String(config.operation === 'add' ? a + b : a - b).length,
  )
  const [answer, setAnswer]   = useState<number[]>(Array(cols).fill(NaN))
  const [carry, setCarry]     = useState<number[]>(Array(cols).fill(0))
  const [exchanges, setExchanges] = useState<Record<number, number>>({})

  const digits = (n: number) =>
    n.toString().padStart(cols, '0').split('').map(Number)

  const dA = digits(a)
  const dB = digits(b)
  const colLabels = COL_LABELS.slice(COL_LABELS.length - cols)

  const setDigit = (col: number, val: string) => {
    const v = parseInt(val.replace(/\D/g, '').slice(-1), 10)
    if (isNaN(v)) return
    const next = [...answer]
    next[col] = v
    setAnswer(next)
  }

  const setCarryDigit = (col: number, val: string) => {
    const v = parseInt(val.replace(/\D/g, '').slice(-1), 10) || 0
    const next = [...carry]
    next[col] = v
    setCarry(next)
  }

  const opSign = config.operation === 'add' ? '+' : '−'

  return (
    <div className="module-column" role="application" aria-label="Column method">
      {/*
        CSS grid: first column = op-sign cell (fixed width),
        remaining cols = digit cells (fixed width each).
        Every row adds one span for the sign cell, so all digit columns
        share the same center lines as the place-value headers.
      */}
      <div
        className="column-grid"
        style={{ '--col-count': cols } as React.CSSProperties}
      >
        {/* ── Place-value header row ── */}
        <span className="col-sign-cell" />
        {colLabels.map(l => (
          <span key={l} className="col-label-cell">{l}</span>
        ))}

        {/* ── Exchange row (subtract only) ── */}
        {config.operation === 'subtract' && (
          <>
            <span className="col-sign-cell" />
            {dA.map((d, i) => (
              <button
                key={`ex-${i}`}
                type="button"
                className="exchange-btn"
                disabled={!!disabled}
                onClick={() => {
                  const v = prompt(`New digit for ${colLabels[i]} column (was ${d}):`, String(d))
                  if (v === null) return
                  const n = parseInt(v.replace(/\D/g, '').slice(-1), 10)
                  if (!isNaN(n)) setExchanges(ex => ({ ...ex, [i]: n }))
                }}
                aria-label={`Exchange ${colLabels[i]}`}
              >
                ↔
              </button>
            ))}
          </>
        )}

        {/* ── Carry row (add only) ── */}
        {config.operation === 'add' && (
          <>
            <span className="col-sign-cell" />
            {carry.map((d, i) => (
              <input
                key={`carry-${i}`}
                className="carry-input"
                inputMode="numeric"
                maxLength={1}
                value={d || ''}
                onChange={e => setCarryDigit(i, e.target.value)}
                disabled={!!disabled}
                aria-label={`Carry ${colLabels[i]}`}
              />
            ))}
          </>
        )}

        {/* ── Top operand (A) ── */}
        <span className="col-sign-cell" />
        {dA.map((d, i) => (
          <span
            key={i}
            className={`col-digit${config.operation === 'subtract' && exchanges[i] !== undefined ? ' col-exchanged' : ''}`}
          >
            {config.operation === 'subtract' && exchanges[i] !== undefined ? exchanges[i] : d}
          </span>
        ))}

        {/* ── Bottom operand (B) with op sign ── */}
        <span className="col-sign-cell col-op-sign">{opSign}</span>
        {dB.map((d, i) => (
          <span key={i} className="col-digit">{d}</span>
        ))}

        {/* ── Divider ── */}
        <div className="col-divider" />

        {/* ── Answer inputs ── */}
        <span className="col-sign-cell" />
        {answer.map((d, i) => (
          <input
            key={i}
            className="col-input"
            inputMode="numeric"
            maxLength={1}
            value={isNaN(d) ? '' : d}
            onChange={e => setDigit(i, e.target.value)}
            disabled={!!disabled}
            aria-label={`${colLabels[i]} digit`}
          />
        ))}
      </div>

      <button
        className="btn-primary module-action-btn"
        onClick={() =>
          onSubmit(
            {
              answer,
              carry,
              exchanges: Object.entries(exchanges).map(([k, v]) => ({ col: +k, value: v })),
            },
            0,
          )
        }
        disabled={disabled || answer.some(isNaN)}
      >
        Check Answer
      </button>
    </div>
  )
}
