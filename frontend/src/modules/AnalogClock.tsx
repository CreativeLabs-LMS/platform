import { useRef, useState } from 'react'
import { Stage, Layer, Line, Circle, Text } from 'react-konva'
import { QuestionProps } from '../types'
import './modules.css'

const SIZE = 300
const CX = SIZE / 2
const CY = SIZE / 2
const RADIUS = 118

function toXY(angleDeg: number, len: number) {
  const rad = (angleDeg * Math.PI) / 180
  return { x: CX + len * Math.cos(rad), y: CY + len * Math.sin(rad) }
}

function angleFromCenter(px: number, py: number): number {
  const dx = px - CX
  const dy = py - CY
  let a = (Math.atan2(dy, dx) * 180) / Math.PI + 90
  return ((a % 360) + 360) % 360
}

export function AnalogClockModule({ question, onSubmit, disabled }: QuestionProps) {
  const config = question.question_data.config as { snapMinutes?: number }
  const snap = config.snapMinutes ?? 5

  // Store raw continuous hour position (0–12 float) and snapped minute
  const [rawHour, setRawHour] = useState(12)
  const [minute, setMinute] = useState(0)
  const [submitted, setSubmitted] = useState(false)
  const [dragHand, setDragHand] = useState<'hour' | 'minute' | null>(null)
  const stageRef = useRef<any>(null)

  const minuteAngle = (minute / 60) * 360 - 90
  const hourAngle = (rawHour / 12) * 360 - 90

  const mTip = toXY(minuteAngle, 88)
  const hTip = toXY(hourAngle, 58)

  const resolvePointer = (): { x: number; y: number } | null => {
    const stage = stageRef.current
    if (!stage) return null
    return stage.getPointerPosition() ?? null
  }

  const applyAngle = (hand: 'hour' | 'minute', px: number, py: number) => {
    const angle = angleFromCenter(px, py)
    if (hand === 'minute') {
      let raw = (angle / 360) * 60
      let snapped = Math.round(raw / snap) * snap
      if (snapped >= 60) snapped = 0
      setMinute(snapped)
    } else {
      // Keep hour as a continuous float so the hand moves smoothly
      let raw = (angle / 360) * 12
      if (raw < 0) raw += 12
      setRawHour(raw)
    }
  }

  const handleDown = () => {
    if (disabled || submitted) return
    const pos = resolvePointer()
    if (!pos) return
    const distM = Math.hypot(pos.x - mTip.x, pos.y - mTip.y)
    const distH = Math.hypot(pos.x - hTip.x, pos.y - hTip.y)
    const distCenter = Math.hypot(pos.x - CX, pos.y - CY)

    if (distCenter > RADIUS + 20) return

    // Priority: hand tip proximity (28px grab zone), then nearest hand
    if (distM < 28 && distM <= distH) {
      setDragHand('minute')
      applyAngle('minute', pos.x, pos.y)
    } else if (distH < 28) {
      setDragHand('hour')
      applyAngle('hour', pos.x, pos.y)
    } else {
      const hand = distM < distH ? 'minute' : 'hour'
      setDragHand(hand)
      applyAngle(hand, pos.x, pos.y)
    }
  }

  const handleMove = () => {
    if (!dragHand || disabled || submitted) return
    const pos = resolvePointer()
    if (!pos) return
    applyAngle(dragHand, pos.x, pos.y)
  }

  const handleUp = () => setDragHand(null)

  const handleSubmit = () => {
    setSubmitted(true)
    const displayHour = Math.round(rawHour) % 12 || 12
    onSubmit({ hour: displayHour, minute }, 0)
  }

  // Render 60 minute ticks + 12 hour markers
  const minuteTicks = Array.from({ length: 60 }, (_, i) => {
    const angle = (i / 60) * 360 - 90
    const isMajor = i % 5 === 0
    const inner = toXY(angle, RADIUS - (isMajor ? 14 : 8))
    const outer = toXY(angle, RADIUS - 2)
    return { i, inner, outer, isMajor }
  })

  const hourNumbers = Array.from({ length: 12 }, (_, i) => {
    const angle = (i / 12) * 360 - 90
    return { num: i === 0 ? 12 : i, pos: toXY(angle, RADIUS - 28) }
  })

  return (
    <div className="module-clock">
      <Stage
        ref={stageRef}
        width={SIZE}
        height={SIZE}
        style={{ cursor: dragHand ? 'grabbing' : 'grab', borderRadius: '50%' }}
        onMouseDown={handleDown}
        onMouseMove={handleMove}
        onMouseUp={handleUp}
        onMouseLeave={handleUp}
        onTouchStart={handleDown}
        onTouchMove={handleMove}
        onTouchEnd={handleUp}
      >
        <Layer>
          {/* Clock face */}
          <Circle x={CX} y={CY} radius={RADIUS + 12} fill="#ffffff" stroke="#4f46e5" strokeWidth={3} shadowColor="#7c3aed" shadowBlur={12} shadowOpacity={0.15} />

          {/* Minute ticks */}
          {minuteTicks.map(({ i, inner, outer, isMajor }) => (
            <Line
              key={i}
              points={[inner.x, inner.y, outer.x, outer.y]}
              stroke={isMajor ? '#4f46e5' : '#cbd5e1'}
              strokeWidth={isMajor ? 2.5 : 1.5}
            />
          ))}

          {/* Hour numbers */}
          {hourNumbers.map(({ num, pos }) => (
            <Text
              key={num}
              x={pos.x - 9}
              y={pos.y - 9}
              text={String(num)}
              fontSize={15}
              fontStyle="bold"
              fill="#1e1b4b"
              align="center"
              width={18}
            />
          ))}

          {/* Hour hand */}
          <Line
            points={[CX, CY, hTip.x, hTip.y]}
            stroke="#1e1b4b"
            strokeWidth={7}
            lineCap="round"
          />

          {/* Minute hand */}
          <Line
            points={[CX, CY, mTip.x, mTip.y]}
            stroke="#4f46e5"
            strokeWidth={4}
            lineCap="round"
          />

          {/* Center cap */}
          <Circle x={CX} y={CY} radius={7} fill="#4f46e5" />

          {/* Grab handles at hand tips (visual affordance) */}
          <Circle
            x={mTip.x} y={mTip.y} radius={11}
            fill="rgba(79,70,229,0.18)"
            stroke="#4f46e5"
            strokeWidth={1.5}
          />
          <Circle
            x={hTip.x} y={hTip.y} radius={9}
            fill="rgba(30,27,75,0.14)"
            stroke="#1e1b4b"
            strokeWidth={1.5}
          />
        </Layer>
      </Stage>

      <p className="clock-drag-hint">Drag the hands to set the time</p>

      <button className="btn-primary module-action-btn" onClick={handleSubmit} disabled={disabled || submitted}>
        Set Time
      </button>
    </div>
  )
}
