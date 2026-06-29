import { useState } from 'react'
import { QuestionProps } from '../types'
import './modules.css'

export function PictogramModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as {
    scale: number
    categories: string[]
    data: Record<string, number>
    unit?: string
  }
  const { scale, categories, data } = config
  const unit = config.unit ?? 'votes'
  const [counts, setCounts] = useState<Record<string, number>>(
    Object.fromEntries(categories.map(c => [c, 0]))
  )
  const [localError, setLocalError] = useState('')

  const addSymbol = (cat: string, amount: number) => {
    if (disabled) return
    setLocalError('')
    setCounts(c => ({ ...c, [cat]: Math.max(0, (c[cat] ?? 0) + amount) }))
  }

  const handleSubmit = () => {
    const allPlaced = categories.every(cat => (counts[cat] ?? 0) > 0)
    if (!allPlaced) {
      setLocalError('Place at least one symbol for every category.')
      return
    }
    setLocalError('')
    onSubmit({ counts }, 0)
  }

  const scaleLabel = scale === 1 ? `1 ${unit.replace(/s$/, '')}` : `${scale} ${unit}`

  return (
    <div className="module-pictogram" role="application" aria-label="Pictogram builder">
      <div className="picto-data-table card">
        <h3>Data table</h3>
        <table>
          <thead>
            <tr><th>Category</th><th>Count</th></tr>
          </thead>
          <tbody>
            {categories.map(cat => (
              <tr key={cat}>
                <td>{cat}</td>
                <td>{data[cat]}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="picto-key">Each ⭐ = {scaleLabel}</p>
      {categories.map(cat => (
        <div key={cat} className="picto-row">
          <span className="picto-label">{cat}</span>
          <div className="picto-symbols">
            {Array.from({ length: Math.floor(counts[cat]) }).map((_, i) => (
              <span key={i} className="picto-star" aria-hidden="true">⭐</span>
            ))}
            {counts[cat] % 1 !== 0 && <span className="picto-half" aria-hidden="true">⯨</span>}
          </div>
          <div className="picto-controls">
            <button type="button" onClick={() => addSymbol(cat, 1)} disabled={disabled} aria-label={`Add symbol for ${cat}`}>+⭐</button>
            <button type="button" onClick={() => addSymbol(cat, 0.5)} disabled={disabled || scale < 2} aria-label={`Add half symbol for ${cat}`}>+½</button>
            <button type="button" onClick={() => addSymbol(cat, -1)} disabled={disabled} aria-label={`Remove symbol for ${cat}`}>−</button>
          </div>
        </div>
      ))}
      {localError && <p className="picto-error" role="alert">{localError}</p>}
      <button className="btn-primary" onClick={handleSubmit} disabled={disabled}>Check Pictogram</button>
    </div>
  )
}
