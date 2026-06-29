import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { Icon } from '../components/Icon'
import './StaffPages.css'

type Pupil = {
  id: string
  display_name: string
  year_group?: number
  class_name?: string
  send_flags?: Record<string, boolean>
}

const FLAG_LABELS: { key: keyof SendFlags; label: string; hint: string }[] = [
  { key: 'dyslexia', label: 'Dyslexia font', hint: 'OpenDyslexic typeface and wider spacing' },
  { key: 'high_contrast', label: 'High contrast', hint: 'Stronger colour contrast across the UI' },
  { key: 'large_targets', label: 'Large targets', hint: 'Bigger tap/click areas for motor needs' },
  { key: 'text_to_speech', label: 'Text-to-speech', hint: 'Read question prompts aloud during practice' },
]

type SendFlags = {
  dyslexia: boolean
  high_contrast: boolean
  large_targets: boolean
  text_to_speech: boolean
}

function parseFlags(raw?: Record<string, boolean>): SendFlags {
  return {
    dyslexia: !!raw?.dyslexia,
    high_contrast: !!raw?.high_contrast,
    large_targets: !!raw?.large_targets,
    text_to_speech: !!raw?.text_to_speech,
  }
}

export default function SENCOPage() {
  const { user } = useAuth()
  const [pupils, setPupils] = useState<Pupil[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState<string | null>(null)
  const [flags, setFlags] = useState<Record<string, SendFlags>>({})

  useEffect(() => {
    api.listClassPupils()
      .then(res => {
        setPupils(res.pupils)
        const map: Record<string, SendFlags> = {}
        for (const p of res.pupils) map[p.id] = parseFlags(p.send_flags)
        setFlags(map)
      })
      .catch(err => setError(err instanceof Error ? err.message : 'Failed to load pupils'))
      .finally(() => setLoading(false))
  }, [])

  const canEdit = user?.role === 'senco' || user?.role === 'headteacher' || user?.role === 'it_admin'

  const toggle = async (pupilId: string, key: keyof SendFlags) => {
    if (!canEdit) return
    const next = { ...flags[pupilId], [key]: !flags[pupilId][key] }
    setFlags(prev => ({ ...prev, [pupilId]: next }))
    setSaving(pupilId)
    try {
      await api.updateSendFlags(pupilId, next)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Save failed')
    } finally {
      setSaving(null)
    }
  }

  return (
    <div className="staff-page page-shell">
      <Link to="/" className="back-link btn-secondary btn-sm">
        <Icon name="arrow-left" size={15} />
        Dashboard
      </Link>

      <header className="staff-header">
        <div>
          <div className="staff-title-row">
            <Icon name="settings" size={22} />
            <h1>SEND Accommodations</h1>
          </div>
          <p className="staff-subtitle">
            {user?.display_name} · Toggle per-pupil accessibility settings
          </p>
        </div>
        <Link to="/staff/interventions" className="btn-secondary">
          <Icon name="users" size={16} />
          Intervention groups
        </Link>
      </header>

      {error && <div className="staff-error" role="alert">{error}</div>}

      {!canEdit && (
        <p className="staff-note">View only — contact SENCO or headteacher to change settings.</p>
      )}

      {loading ? (
        <div className="staff-loading">Loading pupils…</div>
      ) : pupils.length === 0 ? (
        <p className="empty-state">No pupils found in your school.</p>
      ) : (
        <div className="senco-grid">
          {pupils.map(p => (
            <section key={p.id} className="card senco-pupil-card">
              <div className="senco-pupil-header">
                <Link to={`/teacher/pupil/${p.id}`} className="senco-pupil-name">{p.display_name}</Link>
                <span className="senco-pupil-meta">Y{p.year_group ?? '?'} · {p.class_name ?? '—'}</span>
              </div>
              <ul className="senco-flags">
                {FLAG_LABELS.map(f => (
                  <li key={f.key}>
                    <label className="senco-flag-label">
                      <input
                        type="checkbox"
                        checked={flags[p.id]?.[f.key] ?? false}
                        disabled={!canEdit || saving === p.id}
                        onChange={() => toggle(p.id, f.key)}
                      />
                      <span>
                        <strong>{f.label}</strong>
                        <small>{f.hint}</small>
                      </span>
                    </label>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      )}
    </div>
  )
}
