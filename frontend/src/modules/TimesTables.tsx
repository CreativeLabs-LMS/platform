import { useState, useEffect, useRef } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function TimesTablesModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    table?: number
    multiplier: number
    timeLimit?: number
    mtcMode?: boolean
  }
  const table = config.table ?? 6
  const multiplier = config.multiplier
  const mtcMode = config.mtcMode ?? false
  const timeLimit = (config.timeLimit ?? 6) * 1000
  const [answer, setAnswer] = useState('')
  const [timeLeft, setTimeLeft] = useState(timeLimit)
  const submitted = useRef(false)
  const answerRef = useRef(answer)

  useEffect(() => {
    answerRef.current = answer
  }, [answer])

  useEffect(() => {
    submitted.current = false
    setAnswer('')
    setTimeLeft(timeLimit)
  }, [question.id, timeLimit])

  useEffect(() => {
    if (disabled) return
    const interval = setInterval(() => {
      setTimeLeft(t => {
        if (t <= 100) {
          if (!submitted.current) {
            submitted.current = true
            onSubmit({ answer: parseInt(answerRef.current, 10) || -1 }, 0)
          }
          return 0
        }
        return t - 100
      })
    }, 100)
    return () => clearInterval(interval)
  }, [disabled, onSubmit, question.id])

  const handleSubmit = () => {
    if (submitted.current) return
    submitted.current = true
    onSubmit({ answer: parseInt(answer, 10) }, 0)
  }

  const secs = Math.ceil(timeLeft / 1000)
  const pct = (timeLeft / timeLimit) * 100

  return (
    <div className={`module-times-tables ${mtcMode ? 'module-mtc' : ''}`} role="application" aria-label="Times tables rapid recall">
      <div className="tt-timer" role="timer" aria-label={`${secs} seconds remaining`}>
        <div className="tt-timer-bar" style={{ width: `${pct}%` }} />
        <span>{secs}s</span>
      </div>
      <p className="tt-question">{table} × {multiplier} = ?</p>
      <input
        className="input-field tt-input"
        type="number"
        inputMode="numeric"
        value={answer}
        onChange={e => setAnswer(e.target.value)}
        onKeyDown={e => e.key === 'Enter' && answer && handleSubmit()}
        disabled={disabled || submitted.current}
        autoFocus
        aria-label="Your answer"
      />
      {!mtcMode && (
        <button className="btn-primary" onClick={handleSubmit} disabled={disabled || submitted.current || !answer}>
          Submit
        </button>
      )}
    </div>
  )
}
