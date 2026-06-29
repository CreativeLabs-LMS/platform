import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function BODMASModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    equation: string
    steps: string[]
    expectedSteps?: number[]
  }
  const expectedSteps = config.expectedSteps ?? []
  const [stepIndex, setStepIndex] = useState(0)
  const [inputs, setInputs] = useState<number[]>([])
  const [currentInput, setCurrentInput] = useState('')

  const handleStep = () => {
    const val = parseFloat(currentInput)
    if (isNaN(val)) return
    const next = [...inputs, val]
    setInputs(next)
    setCurrentInput('')

    setStepIndex(s => s + 1)

    if (next.length >= expectedSteps.length) {
      onSubmit({ steps: next }, 0)
    }
  }

  return (
    <div className="module-bodmas" role="application" aria-label="Order of operations">
      <div className="bodmas-card">
        <h3>BODMAS</h3>
        <p>Brackets · Orders · Division · Multiplication · Addition · Subtraction</p>
      </div>
      <div className="bodmas-equation" aria-live="polite">{config.equation}</div>
      {stepIndex < config.steps.length && (
        <div className="bodmas-step">
          <p>Solve: <strong>{config.steps[stepIndex]}</strong></p>
          <input
            className="input-field"
            type="number"
            value={currentInput}
            onChange={e => setCurrentInput(e.target.value)}
            disabled={disabled}
            aria-label="Step answer"
          />
          <button className="btn-primary" onClick={handleStep} disabled={disabled || !currentInput}>Enter Step</button>
        </div>
      )}
    </div>
  )
}
