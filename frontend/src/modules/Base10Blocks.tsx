import { useState } from 'react'
import { DndContext, DragEndEvent, useDraggable, useDroppable } from '@dnd-kit/core'
import { QuestionProps } from '../types'
import './modules.css'

type ColKey = 'thousands' | 'hundreds' | 'tens' | 'ones'

const COL_LABELS: Record<ColKey, string> = {
  thousands: '1000s',
  hundreds: '100s',
  tens: '10s',
  ones: '1s',
}

function DraggableBlock({ id, type, label, valueLabel }: { id: string; type: string; label: string; valueLabel: string }) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({ id })
  const style = transform ? { transform: `translate(${transform.x}px, ${transform.y}px)`, zIndex: isDragging ? 100 : 1 } : undefined
  return (
    <div ref={setNodeRef} className="block-bank-item" style={style} {...listeners} {...attributes} aria-label={label}>
      <span className="block-value-label">{valueLabel}</span>
      <div className={`block block-${type}`}>
        {type === 'thousand' && <span className="block-thousand-face" aria-hidden="true" />}
        {type === 'hundred' && <span className="block-grid" />}
        {type === 'ten' && <span className="block-rod" />}
        {type === 'one' && <span className="block-cube" />}
      </div>
    </div>
  )
}

function DropColumn({ id, label, count, colType }: { id: string; label: string; count: number; colType: string }) {
  const { setNodeRef, isOver } = useDroppable({ id })
  return (
    <div ref={setNodeRef} className={`b10-column ${isOver ? 'over' : ''}`}>
      <span className="b10-column-label">{label}</span>
      <div className="b10-drop-zone">
        {count > 0 && Array.from({ length: count }).map((_, i) => (
          <div key={i} className={`block block-${colType} block-placed`} aria-hidden="true" />
        ))}
      </div>
    </div>
  )
}

export function Base10BlocksModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { target: number }
  const target = config.target
  const needsThousands = target >= 1000
  const [counts, setCounts] = useState<Record<ColKey, number>>({
    thousands: 0, hundreds: 0, tens: 0, ones: 0,
  })

  const cols: { key: ColKey; type: string }[] = [
    ...(needsThousands ? [{ key: 'thousands' as ColKey, type: 'thousand' }] : []),
    { key: 'hundreds', type: 'hundred' },
    { key: 'tens', type: 'ten' },
    { key: 'ones', type: 'one' },
  ]

  const handleDragEnd = (e: DragEndEvent) => {
    if (disabled) return
    const col = e.over?.id as string | undefined
    const blockType = e.active.id as string
    if (!col || !col.startsWith('col-')) return
    const key = col.replace('col-', '') as ColKey
    const mapping: Record<string, ColKey> = {
      'bank-thousand': 'thousands',
      'bank-hundred': 'hundreds',
      'bank-ten': 'tens',
      'bank-one': 'ones',
    }
    if (mapping[blockType] === key) {
      setCounts(c => ({ ...c, [key]: c[key] + 1 }))
    }
  }

  return (
    <div className="module-base10" role="application" aria-label="Base 10 blocks place value">
      <p className="target-display">Target: <strong>{target}</strong></p>
      <DndContext onDragEnd={handleDragEnd}>
        <div className="b10-workspace">
          <div className="b10-bank">
            <div className="b10-bank-blocks">
              {needsThousands && (
                <DraggableBlock id="bank-thousand" type="thousand" label="Thousand block, value 1000" valueLabel="1000" />
              )}
              <DraggableBlock id="bank-hundred" type="hundred" label="Hundred flat, value 100" valueLabel="100" />
              <DraggableBlock id="bank-ten" type="ten" label="Ten rod, value 10" valueLabel="10" />
              <DraggableBlock id="bank-one" type="one" label="One cube, value 1" valueLabel="1" />
            </div>
          </div>
          <div className={`b10-columns ${needsThousands ? 'b10-columns-wide' : ''}`}>
            {cols.map(c => (
              <DropColumn
                key={c.key}
                id={`col-${c.key}`}
                label={COL_LABELS[c.key]}
                count={counts[c.key]}
                colType={c.type}
              />
            ))}
          </div>
        </div>
      </DndContext>
      <div className="b10-actions">
        <button className="btn-primary module-action-btn" onClick={() => onSubmit({ type: 'base10_blocks', ...counts, target }, 0)} disabled={disabled}>
          Check Answer
        </button>
      </div>
    </div>
  )
}
