import { useState } from 'react'
import { DndContext, DragEndEvent, useDraggable, useDroppable } from '@dnd-kit/core'
import { QuestionProps } from '../types'
import './modules.css'

const SHAPE_PROPS: Record<string, { quad: boolean; rightAngle: boolean; label: string }> = {
  square:                  { quad: true,  rightAngle: true,  label: 'Square' },
  rectangle:               { quad: true,  rightAngle: true,  label: 'Rectangle' },
  rhombus:                 { quad: true,  rightAngle: false, label: 'Rhombus' },
  kite:                    { quad: true,  rightAngle: false, label: 'Kite' },
  'right-angled triangle': { quad: false, rightAngle: true,  label: 'Right-angled triangle' },
  'equilateral triangle':  { quad: false, rightAngle: false, label: 'Equilateral triangle' },
}

const ZONES: Record<string, { quad: boolean; right: boolean; label: string }> = {
  quad_yes_right_yes: { quad: true,  right: true,  label: 'Quadrilateral · Right angles' },
  quad_yes_right_no:  { quad: true,  right: false, label: 'Quadrilateral · No right angles' },
  quad_no_right_yes:  { quad: false, right: true,  label: 'Not quadrilateral · Right angles' },
  quad_no_right_no:   { quad: false, right: false, label: 'Not quadrilateral · No right angles' },
}

function correctZone(shape: string): string {
  const p = SHAPE_PROPS[shape]
  if (!p) return ''
  return `quad_${p.quad ? 'yes' : 'no'}_right_${p.rightAngle ? 'yes' : 'no'}`
}

function ShapeSVG({ shape, size = 64 }: { shape: string; size?: number }) {
  const s = size
  const pad = Math.round(s * 0.1)
  const inner = s - pad * 2

  switch (shape) {
    case 'square':
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <rect x={pad} y={pad} width={inner} height={inner} rx="3"
            fill="#ddd6fe" stroke="#7c3aed" strokeWidth="2.5" />
          <polyline
            points={`${pad + 12},${pad} ${pad + 12},${pad + 12} ${pad},${pad + 12}`}
            fill="none" stroke="#7c3aed" strokeWidth="2"
          />
        </svg>
      )
    case 'rectangle': {
      const rh = Math.round(inner * 0.6)
      const ry = pad + Math.round((inner - rh) / 2)
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <rect x={pad} y={ry} width={inner} height={rh} rx="3"
            fill="#e0e7ff" stroke="#4f46e5" strokeWidth="2.5" />
          <polyline
            points={`${pad + 12},${ry} ${pad + 12},${ry + 12} ${pad},${ry + 12}`}
            fill="none" stroke="#4f46e5" strokeWidth="2"
          />
        </svg>
      )
    }
    case 'rhombus': {
      const mx = s / 2, my = s / 2
      const hw = inner * 0.46, hh = inner * 0.46
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <polygon
            points={`${mx},${my - hh} ${mx + hw},${my} ${mx},${my + hh} ${mx - hw},${my}`}
            fill="#c7d2fe" stroke="#4f46e5" strokeWidth="2.5"
          />
        </svg>
      )
    }
    case 'kite': {
      const mx = s / 2
      const top = pad, bot = s - pad
      const mid = pad + Math.round(inner * 0.38)
      const hw = Math.round(inner * 0.38)
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <polygon
            points={`${mx},${top} ${mx + hw},${mid} ${mx},${bot} ${mx - hw},${mid}`}
            fill="#fde68a" stroke="#d97706" strokeWidth="2.5"
          />
        </svg>
      )
    }
    case 'right-angled triangle': {
      const x1 = pad, y1 = s - pad, x2 = s - pad, y2 = s - pad, x3 = pad, y3 = pad
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <polygon
            points={`${x1},${y1} ${x2},${y2} ${x3},${y3}`}
            fill="#bbf7d0" stroke="#059669" strokeWidth="2.5"
          />
          <polyline
            points={`${x1},${y1 - 12} ${x1 + 12},${y1 - 12} ${x1 + 12},${y1}`}
            fill="none" stroke="#059669" strokeWidth="2"
          />
        </svg>
      )
    }
    case 'equilateral triangle': {
      const mx = s / 2
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <polygon
            points={`${mx},${pad} ${s - pad},${s - pad} ${pad},${s - pad}`}
            fill="#fde68a" stroke="#d97706" strokeWidth="2.5"
          />
        </svg>
      )
    }
    default:
      return (
        <svg width={s} height={s} viewBox={`0 0 ${s} ${s}`} aria-hidden="true">
          <circle cx={s / 2} cy={s / 2} r={inner / 2} fill="#e0e7ff" stroke="#6366f1" strokeWidth="2.5" />
        </svg>
      )
  }
}

function ShapeCard({ id, shape }: { id: string; shape: string }) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({ id })
  const style = transform
    ? { transform: `translate(${transform.x}px, ${transform.y}px)`, opacity: isDragging ? 0.45 : 1, zIndex: isDragging ? 100 : 1 }
    : undefined
  return (
    <div
      ref={setNodeRef}
      className="shape-card"
      style={style}
      {...listeners}
      {...attributes}
      aria-label={SHAPE_PROPS[shape]?.label ?? shape}
      title={SHAPE_PROPS[shape]?.label ?? shape}
    >
      <ShapeSVG shape={shape} size={60} />
      <span className="shape-card-label">{SHAPE_PROPS[shape]?.label ?? shape}</span>
    </div>
  )
}

function DropZone({
  id,
  label,
  placedShapes,
  wrongShapes,
}: {
  id: string
  label: string
  placedShapes: string[]
  wrongShapes: Set<string>
}) {
  const { setNodeRef, isOver } = useDroppable({ id })
  return (
    <div ref={setNodeRef} className={`shape-drop${isOver ? ' over' : ''}`}>
      <span className="zone-label">{label}</span>
      <div className="zone-shapes-grid">
        {placedShapes.map(s => (
          <div
            key={s}
            className={`zone-shape-chip${wrongShapes.has(s) ? ' zone-shape-wrong' : ''}`}
            title={SHAPE_PROPS[s]?.label ?? s}
          >
            <ShapeSVG shape={s} size={52} />
          </div>
        ))}
      </div>
    </div>
  )
}

const DELAY_MS = 4500

export function ShapeMatrixModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { shapes: string[]; mode?: 'carroll' | 'venn' }
  const mode = config.mode ?? 'carroll'
  const shapes = config.shapes ?? Object.keys(SHAPE_PROPS)
  const [placements, setPlacements] = useState<Record<string, string>>({})
  const [holding, setHolding] = useState<string[]>(shapes)
  const [wrongShapes, setWrongShapes] = useState<Set<string>>(new Set())
  const [delaying, setDelaying] = useState(false)

  const handleDragEnd = (e: DragEndEvent) => {
    if (disabled) return
    const shape = e.active.id as string
    const zone = e.over?.id as string
    if (!zone || !ZONES[zone]) return
    setPlacements(p => ({ ...p, [shape]: zone }))
    setHolding(h => h.filter(s => s !== shape))
  }

  const handleSubmit = () => {
    const wrong = new Set(
      Object.keys(placements).filter(s => placements[s] !== correctZone(s))
    )

    if (wrong.size > 0) {
      setWrongShapes(wrong)
      setDelaying(true)
      setTimeout(() => {
        setWrongShapes(new Set())
        setDelaying(false)
        onSubmit({ placements }, 0)
      }, DELAY_MS)
    } else {
      onSubmit({ placements }, 0)
    }
  }

  return (
    <div
      className="module-shape-matrix"
      role="application"
      aria-label={mode === 'venn' ? 'Shape classification Venn diagram' : 'Shape classification Carroll diagram'}
    >
      <DndContext onDragEnd={handleDragEnd}>
        {holding.length > 0 && (
          <div className="shape-holding">
            <p className="shape-holding-label">Drag each shape into the correct box:</p>
            <div className="shape-holding-row">
              {holding.map(s => (
                <ShapeCard key={s} id={s} shape={s} />
              ))}
            </div>
          </div>
        )}
        <div className="carroll-grid">
          {Object.entries(ZONES).map(([id]) => (
            <DropZone
              key={id}
              id={id}
              label={ZONES[id].label}
              placedShapes={shapes.filter(s => placements[s] === id)}
              wrongShapes={wrongShapes}
            />
          ))}
        </div>
      </DndContext>

      {delaying && (
        <p className="shape-mistake-hint" role="alert">
          Look carefully at where each shape is placed — check the category labels!
        </p>
      )}

      <button
        className="btn-primary module-action-btn"
        onClick={handleSubmit}
        disabled={disabled || holding.length > 0 || delaying}
      >
        {delaying ? 'Review your answer…' : 'Check Answer'}
      </button>
    </div>
  )
}
