import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { User, SkillRating, MTCAssessment } from '../types'
import { MTCHeatMap, MTCResult } from '../components/MTCHeatMap'
import { MTCAssessmentPanel } from '../components/MTCAssessmentPanel'
import { normalizeMTCAssessment } from '../lib/mtc'
import { Icon } from '../components/Icon'
import './PupilDetailPage.css'

export default function PupilDetailPage() {
  const { id } = useParams<{ id: string }>()
  const { user } = useAuth()
  const [pupil, setPupil] = useState<User | null>(null)
  const [skills, setSkills] = useState<SkillRating[]>([])
  const [mtcResults, setMtcResults] = useState<MTCResult[]>([])
  const [mtcAnalysis, setMtcAnalysis] = useState<MTCAssessment | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!id) return
    Promise.all([api.getPupil(id), api.getPupilMTC(id).catch(() => null)])
      .then(([data, mtc]) => {
        setPupil(data.pupil)
        setSkills(data.skills as SkillRating[])
        if (mtc?.latest_results?.length) {
          setMtcResults(mtc.latest_results.map(r => ({
            table: r.factor_a,
            multiplier: r.factor_b,
            correct: r.is_correct,
          })))
          setMtcAnalysis(normalizeMTCAssessment(mtc.analysis))
        }
      })
      .finally(() => setLoading(false))
  }, [id])

  if (loading) return <div className="pupil-detail loading-screen">Loading pupil data…</div>
  if (!pupil) return <div className="pupil-detail loading-screen">Pupil not found.</div>

  return (
    <div className="pupil-detail page-shell">
      <Link to="/" className="back-link btn-secondary btn-sm">
        <Icon name="arrow-left" size={15} />
        Dashboard
      </Link>
      <header className="pupil-detail-header card">
        <div className="pupil-detail-avatar">
          <Icon name="user" size={28} />
        </div>
        <div>
          <h1>{pupil.display_name}</h1>
          <p>Year {pupil.year_group} · {pupil.class_name}</p>
        </div>
      </header>

      {(user?.role === 'senco' || user?.role === 'headteacher') && pupil && (
        <SendFlagsPanel pupil={pupil} onUpdate={flags => setPupil({ ...pupil, send_flags: flags })} />
      )}

      {mtcResults.length > 0 && mtcAnalysis && (
        <section className="card mtc-teacher-section">
          <div className="section-header-row" style={{ marginBottom: 16 }}>
            <Icon name="zap" size={18} style={{ color: '#b45309' }} />
            <h2>Times Tables Assessment</h2>
          </div>
          <MTCHeatMap results={mtcResults} yearGroup={pupil.year_group ?? 3} />
          <MTCAssessmentPanel analysis={mtcAnalysis} title="Intervention guide" />
        </section>
      )}

      <section className="card">
        <div className="section-header-row" style={{ marginBottom: 16 }}>
          <Icon name="layers" size={18} style={{ color: 'var(--color-primary)' }} />
          <h2>Skill Matrix</h2>
        </div>
        {skills.length === 0 ? (
          <p>No practice data yet.</p>
        ) : (
          <table className="skill-matrix">
            <thead>
              <tr>
                <th>Sub-skill</th>
                <th>EMS</th>
                <th>Level</th>
                <th>Attempts</th>
                <th>Streak</th>
              </tr>
            </thead>
            <tbody>
              {skills.map(s => (
                <tr key={s.sub_skill_key}>
                  <td>{s.title || s.sub_skill_key}</td>
                  <td>{s.ems.toFixed(3)}</td>
                  <td>{s.mastery_level}</td>
                  <td>{s.total_attempts}</td>
                  <td>{s.correct_streak}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      <button className="btn-secondary print-btn" onClick={() => window.print()}>
        <Icon name="book" size={16} />
        Print Intervention Sheet
      </button>
    </div>
  )
}

const SEND_FLAGS = [
  { key: 'dyslexia', label: 'Dyslexia font' },
  { key: 'high_contrast', label: 'High contrast' },
  { key: 'large_targets', label: 'Large targets' },
  { key: 'text_to_speech', label: 'Text-to-speech' },
] as const

function SendFlagsPanel({ pupil, onUpdate }: { pupil: User; onUpdate: (flags: Record<string, boolean>) => void }) {
  const flags = (pupil.send_flags ?? {}) as Record<string, boolean>
  const [saving, setSaving] = useState(false)

  const toggle = async (key: string) => {
    const next = { ...flags, [key]: !flags[key] }
    setSaving(true)
    try {
      await api.updateSendFlags(pupil.id, next)
      onUpdate(next)
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="card" style={{ marginBottom: 16 }}>
      <div className="section-header-row" style={{ marginBottom: 12 }}>
        <Icon name="settings" size={18} />
        <h2>SEND Accommodations</h2>
      </div>
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12 }}>
        {SEND_FLAGS.map(f => (
          <label key={f.key} style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
            <input type="checkbox" checked={!!flags[f.key]} disabled={saving} onChange={() => toggle(f.key)} />
            {f.label}
          </label>
        ))}
      </div>
    </section>
  )
}
