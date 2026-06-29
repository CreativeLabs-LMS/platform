import { useState, useMemo } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

function buildRectCells(width: number, height: number): Set<string> {
  const cells = new Set<string>()
  for (let r = 0; r < height; r++) {
    for (let c = 0; c < width; c++) {
      cells.add(`${r},${c}`)
    }
  }
  return cells
}

function buildLShape(): Set<string> {
  const cells = new Set<string>()
  for (let r = 0; r < 3; r++) for (let c = 0; c < 2; c++) cells.add(`${r},${c}`)
  for (let r = 3; r < 5; r++) for (let c = 0; c < 4; c++) cells.add(`${r},${c}`)
  return cells
}

export function PerimeterAreaModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    mode: 'area' | 'perimeter'
    shape: string
    width?: number
    height?: number
  }
  const mode = config.mode ?? 'area'
  const [clicked, setClicked] = useState<Set<string>>(new Set())
  const [numericAnswer, setNumericAnswer] = useState('')

  const shapeCells = useMemo(() => {
    if (config.shape === 'L') return buildLShape()
    return buildRectCells(config.width ?? 4, config.height ?? 3)
  }, [config])

  const maxR = Math.max(...[...shapeCells].map(k => +k.split(',')[0])) + 1
  const maxC = Math.max(...[...shapeCells].map(k => +k.split(',')[1])) + 1

  const toggleCell = (key: string) => {
    if (disabled || !shapeCells.has(key)) return
    setClicked(prev => {
      const next = new Set(prev)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      return next
    })
  }

  const handleCountSubmit = () => {
    if (mode === 'area') {
      onSubmit({ count: clicked.size, answer: parseInt(numericAnswer, 10) || clicked.size, mode: 'count' }, 0)
    } else {
      onSubmit({ count: clicked.size, mode: 'count' }, 0)
    }
  }

  return (
    <div className="module-perimeter-area" role="application" aria-label={mode === 'area' ? 'Area counting grid' : 'Perimeter tracing'}>
      <p className="grid-label">Each square = 1 cm²</p>
      <div className="dot-grid" style={{ gridTemplateColumns: `repeat(${maxC}, 48px)` }}>
        {Array.from({ length: maxR * maxC }).map((_, i) => {
          const r = Math.floor(i / maxC)
          const c = i % maxC
          const key = `${r},${c}`
          const inShape = shapeCells.has(key)
          const selected = clicked.has(key)
          return (
            <button
              key={key}
              type="button"
              className={`grid-cell ${inShape ? 'in-shape' : ''} ${selected ? 'selected' : ''}`}
              onClick={() => toggleCell(key)}
              disabled={disabled || !inShape}
              aria-label={inShape ? `Cell row ${r + 1} column ${c + 1}` : undefined}
              tabIndex={inShape ? 0 : -1}
            />
          )
        })}
      </div>
      {mode === 'area' && clicked.size === shapeCells.size && (
        <input
          className="input-field"
          type="number"
          placeholder="What is the area in cm²?"
          value={numericAnswer}
          onChange={e => setNumericAnswer(e.target.value)}
          disabled={disabled}
        />
      )}
      <button className="btn-primary" onClick={handleCountSubmit} disabled={disabled || clicked.size === 0}>
        Submit Answer
      </button>
    </div>
  )
}
