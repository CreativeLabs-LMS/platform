import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function NumberBondsModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    target: number
    given?: number
    mode?: 'partner' | 'sum'
  }
  const [answer, setAnswer] = useState('')

  const submit = () => {
    const val = parseInt(answer, 10)
    if (isNaN(val)) return
    if (config.mode === 'sum') {
      onSubmit({ answer: val }, 0)
    } else {
      onSubmit({ partners: [val] }, 0)
    }
  }

  return (
    <div className="module-number-bonds" role="application" aria-label="Number bonds">
      <div className="bonds-diagram">
        {/* Whole (top node) */}
        <div className="bonds-whole-node">
          <span className="bonds-whole-value">{config.target}</span>
        </div>

        {/* Connecting branches */}
        <svg className="bonds-branches" viewBox="0 0 200 52" aria-hidden="true" preserveAspectRatio="none">
          <line x1="100" y1="0" x2="34" y2="52" stroke="var(--color-primary)" strokeWidth="2.5" strokeLinecap="round" />
          <line x1="100" y1="0" x2="166" y2="52" stroke="var(--color-primary)" strokeWidth="2.5" strokeLinecap="round" />
        </svg>

        {/* Part nodes (bottom) */}
        <div className="bonds-parts-row">
          <div className="bonds-part-node">
            <span className="bonds-part-value">{config.given}</span>
          </div>
          <div className="bonds-part-node bonds-part-node--input">
            <input
              className="bonds-answer-field"
              inputMode="numeric"
              value={answer}
              onChange={e => setAnswer(e.target.value)}
              onKeyDown={e => e.key === 'Enter' && !disabled && answer && submit()}
              disabled={disabled}
              aria-label="Your answer"
              placeholder="?"
              autoFocus
            />
          </div>
        </div>
      </div>

      <button className="btn-primary module-action-btn" onClick={submit} disabled={disabled || !answer}>
        Check Answer
      </button>
    </div>
  )
}
