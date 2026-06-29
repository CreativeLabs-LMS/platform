import { useState, useRef } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

function getTicks(min: number, max: number) {
  const range = max - min
  let major: number, minor: number
  if (range <= 20)       { major = 5;   minor = 1 }
  else if (range <= 50)  { major = 10;  minor = 5 }
  else if (range <= 100) { major = 10;  minor = 5 }
  else if (range <= 500) { major = 50;  minor = 10 }
  else if (range <= 1000){ major = 100; minor = 50 }
  else                   { major = 200; minor = 100 }

  const ticks: { value: number; isMajor: boolean }[] = []
  for (let v = min; v <= max; v += minor) {
    ticks.push({ value: v, isMajor: (v - min) % major === 0 })
  }
  return { ticks, major }
}

export function NumberLineModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { min: number; max: number; target: number; showTicks?: boolean }
  const { min, max } = config
  const [placement, setPlacement] = useState<number | null>(null)
  const [submitted, setSubmitted] = useState(false)
  const lineRef = useRef<HTMLDivElement>(null)

  const handleClick = (e: React.MouseEvent<HTMLDivElement>) => {
    if (disabled || submitted) return
    const rect = lineRef.current!.getBoundingClientRect()
    const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width))
    setPlacement(Math.round(min + ratio * (max - min)))
  }

  const handleSubmit = () => {
    if (placement === null) return
    setSubmitted(true)
    onSubmit({ placement }, 0)
  }

  const toPercent = (v: number) => ((v - min) / (max - min)) * 100
  const { ticks } = getTicks(min, max)

  return (
    <div className="module-number-line" role="application" aria-label="Number line estimator">
      <div className="nl-labels">
        <span>{min}</span>
        <span>{max}</span>
      </div>

      <div
        ref={lineRef}
        className="nl-track"
        onClick={handleClick}
        role="slider"
        aria-valuemin={min}
        aria-valuemax={max}
        aria-valuenow={placement ?? min}
      >
        <div className="nl-line" />

        {/* Tick marks */}
        {ticks.map(({ value, isMajor }) => (
          <div
            key={value}
            className={`nl-tick-mark ${isMajor ? 'nl-tick-major' : 'nl-tick-minor'}`}
            style={{ left: `${toPercent(value)}%` }}
            aria-hidden="true"
          >
            {isMajor && value !== min && value !== max && (
              <span className="nl-tick-label">{value}</span>
            )}
          </div>
        ))}

        {/* Pupil marker */}
        {placement !== null && (
          <div
            className="nl-marker pupil"
            style={{ left: `${toPercent(placement)}%` }}
            aria-label={`Your placement: ${placement}`}
          />
        )}

        {/* Correct answer marker (after submit) */}
        {submitted && (
          <div
            className="nl-marker correct"
            style={{ left: `${toPercent(config.target)}%` }}
            aria-label={`Correct: ${config.target}`}
          />
        )}
      </div>

      <button
        className="btn-primary module-action-btn"
        onClick={handleSubmit}
        disabled={disabled || placement === null || submitted}
      >
        Check Answer
      </button>
    </div>
  )
}
