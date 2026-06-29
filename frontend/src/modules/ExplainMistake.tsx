import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function ExplainMistakeModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    worked: string
    correctAnswer?: string
    keywords?: string[]
  }
  const [explanation, setExplanation] = useState('')
  const [correctVal, setCorrectVal] = useState('')

  const submit = () => {
    onSubmit({
      explanation: explanation.trim(),
      correct_answer: correctVal.trim(),
    }, 0)
  }

  return (
    <div className="module-explain-mistake" role="application" aria-label="Explain the mistake">
      <div className="explain-worked card">
        <p className="explain-label">Worked example (with a mistake):</p>
        <p className="explain-equation">{config.worked}</p>
      </div>
      <label className="explain-field">
        Explain why this is wrong
        <textarea className="input-field explain-textarea" rows={4} value={explanation}
          onChange={e => setExplanation(e.target.value)} disabled={disabled} />
      </label>
      {config.correctAnswer && (
        <label className="explain-field">
          Write the correct answer
          <input className="input-field" value={correctVal} onChange={e => setCorrectVal(e.target.value)} disabled={disabled} />
        </label>
      )}
      <button className="btn-primary" onClick={submit} disabled={disabled || explanation.length < 10}>Submit</button>
    </div>
  )
}
