import './MTCHeatMap.css'

export interface MTCResult {
  table: number
  multiplier: number
  correct: boolean
  response_time_ms?: number
}

interface Props {
  results: MTCResult[]
  yearGroup: number
}

const TABLES_Y3 = [2, 3, 4, 5, 8, 10]
const TABLES_Y4 = [2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]

function cellStats(results: MTCResult[], table: number, mult: number) {
  const matches = results.filter(r => r.table === table && r.multiplier === mult)
  if (matches.length === 0) return null
  const correct = matches.filter(r => r.correct).length
  return { pct: Math.round((correct / matches.length) * 100), count: matches.length }
}

function cellColor(pct: number) {
  if (pct < 60) return 'red'
  if (pct < 80) return 'amber'
  return 'green'
}

export function MTCHeatMap({ results, yearGroup }: Props) {
  const tables = yearGroup >= 4 ? TABLES_Y4 : TABLES_Y3
  const colWidth = 56

  return (
    <div className="mtc-heatmap" role="img" aria-label="Times tables accuracy heat map">
      <div
        className="heatmap-grid"
        style={{ gridTemplateColumns: `${colWidth}px repeat(${tables.length}, ${colWidth}px)` }}
      >
        <div className="heatmap-corner" />
        {tables.map(t => (
          <div key={`h-${t}`} className="heatmap-header">×{t}</div>
        ))}
        {tables.map(row => (
          <div key={`row-${row}`} className="heatmap-row" style={{ display: 'contents' }}>
            <div className="heatmap-row-label">×{row}</div>
            {tables.map(col => {
              const stat = cellStats(results, row, col)
              const pct = stat?.pct ?? -1
              return (
                <div
                  key={`${row}-${col}`}
                  className={`heatmap-cell ${stat ? cellColor(pct) : 'empty'}`}
                  title={stat ? `${row}×${col}: ${pct}%` : `${row}×${col}: not tested`}
                >
                  {stat ? `${pct}%` : '·'}
                </div>
              )
            })}
          </div>
        ))}
      </div>
      <div className="heatmap-legend">
        <span><i className="legend-dot green" /> 80%+ Secure</span>
        <span><i className="legend-dot amber" /> 60–79% Developing</span>
        <span><i className="legend-dot red" /> Below 60% Practice more</span>
      </div>
    </div>
  )
}
