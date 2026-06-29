import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { api } from '../api/client'
import { CurriculumModule } from '../types'
import { Icon, IconName } from '../components/Icon'
import './PupilHome.css'

const STRAND_META: Record<string, { label: string; icon: IconName; color: string; gradient: string }> = {
  place_value: { label: 'Place Value', icon: 'layers', color: '#7c3aed', gradient: 'linear-gradient(135deg,#ede9fe,#ddd6fe)' },
  fractions:   { label: 'Fractions',   icon: 'divide',   color: '#f97316', gradient: 'linear-gradient(135deg,#fff7ed,#fed7aa)' },
  arithmetic:  { label: 'Arithmetic',  icon: 'plus-circle', color: '#10b981', gradient: 'linear-gradient(135deg,#d1fae5,#a7f3d0)' },
  geometry:    { label: 'Geometry & Measurement', icon: 'triangle', color: '#7c3aed', gradient: 'linear-gradient(135deg,#ede9fe,#c4b5fd)' },
  statistics:  { label: 'Statistics',  icon: 'bar-chart', color: '#06b6d4', gradient: 'linear-gradient(135deg,#cffafe,#a5f3fc)' },
}

function greeting(name: string) {
  const h = new Date().getHours()
  if (h < 12) return `Good morning, ${name}!`
  if (h < 17) return `Good afternoon, ${name}!`
  return `Good evening, ${name}!`
}

export default function PupilHome() {
  const { user, logout } = useAuth()
  const [modules, setModules] = useState<CurriculumModule[]>([])
  const [assessments, setAssessments] = useState<{ id: string; title: string; type: string; question_count: number }[]>([])
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    const yearGroup = user?.year_group ?? 4
    Promise.all([
      api.getModules(),
      api.listAssessments().catch(() => ({ assessments: [] })),
    ]).then(([res, assessmentsRes]) => {
      setModules((res.modules ?? []).filter(m => m.year_group <= yearGroup))
      setAssessments(assessmentsRes.assessments.filter(a => a.year_group <= yearGroup))
    }).finally(() => setLoading(false))
  }, [user?.year_group])

  const strands = Object.entries(
    modules.reduce<Record<string, CurriculumModule[]>>((acc, m) => {
      if (!acc[m.strand]) acc[m.strand] = []
      acc[m.strand].push(m)
      return acc
    }, {})
  )

  return (
    <div className="pupil-home page-shell">
      <header className="pupil-header">
        <div className="pupil-header-text">
          <div className="pupil-greeting">
            <h1>{greeting(user?.display_name ?? 'there')}</h1>
            <span className="badge badge-primary">Year {user?.year_group}</span>
          </div>
          <p className="pupil-subtitle">Ready to practise? Pick something below.</p>
        </div>
        <button className="btn-secondary signout-btn" onClick={logout}>
          <Icon name="log-out" size={16} />
          Sign out
        </button>
      </header>

      <section className="quick-actions grid-auto">
        {(user?.year_group === 3 || user?.year_group === 4) && (
          <Link to="/practice?mode=mtc" className="action-card card mtc-card">
            <div className="action-card-icon mtc-icon">
              <Icon name="zap" size={28} />
            </div>
            <div className="action-card-body">
              <h2>{user?.year_group === 4 ? 'MTC Check Practice' : 'Times Tables Check'}</h2>
              <p>
                {user?.year_group === 4
                  ? '25 questions · 6 seconds each — just like the real MTC.'
                  : '20 questions · 6 seconds each · Year 3 tables.'}
              </p>
            </div>
            <span className="action-cta">
              Start check
              <Icon name="arrow-right" size={16} />
            </span>
          </Link>
        )}

        <Link to="/practice" className="action-card card practice-card">
          <div className="action-card-icon practice-icon">
            <Icon name="pencil" size={28} />
          </div>
          <div className="action-card-body">
            <h2>Today's Practice</h2>
            <p>Mixed session — up to 20 questions picked just for you.</p>
          </div>
          <span className="action-cta">
            Let's go
            <Icon name="arrow-right" size={16} />
          </span>
        </Link>

        <Link to="/progress" className="action-card card progress-card">
          <div className="action-card-icon progress-icon">
            <Icon name="star-filled" size={28} />
          </div>
          <div className="action-card-body">
            <h2>My Progress</h2>
            <p>See your skills, star badges, and constellation map.</p>
          </div>
          <span className="action-cta">
            View progress
            <Icon name="arrow-right" size={16} />
          </span>
        </Link>

        {assessments.map(a => (
          <div key={a.id} className="action-card card assessment-card">
            <div className="action-card-icon practice-icon">
              <Icon name="book" size={28} />
            </div>
            <div className="action-card-body">
              <h2>{a.title}</h2>
              <p>{a.type.replace(/_/g, ' ')} · {a.question_count} questions</p>
            </div>
            <button className="action-cta btn-link-style" onClick={async () => {
              await api.startAssessment(a.id)
              navigate('/practice')
            }}>
              Start
              <Icon name="arrow-right" size={16} />
            </button>
          </div>
        ))}
      </section>

      <section className="subjects-section">
        <div className="subjects-heading">
          <h2 className="section-title">Choose a subject</h2>
          <p className="section-sub">Pick a topic to practise, or try Today's Practice for a mix of everything.</p>
        </div>

        {loading ? (
          <div className="subjects-loading">
            <div className="skeleton-grid">
              {[1, 2, 3, 4].map(i => <div key={i} className="skeleton-card" />)}
            </div>
          </div>
        ) : (
          <div className="subjects-grid grid-auto-sm">
            {strands.map(([strand, items]) => {
              const meta = STRAND_META[strand] ?? { label: strand, icon: 'book' as IconName, color: '#7c3aed', gradient: 'linear-gradient(135deg,#ede9fe,#ddd6fe)' }
              return (
                <Link
                  key={strand}
                  to={`/practice?strand=${encodeURIComponent(strand)}`}
                  className="subject-card card"
                  style={{ '--strand-color': meta.color, '--strand-gradient': meta.gradient } as React.CSSProperties}
                >
                  <div className="subject-icon-wrap">
                    <Icon name={meta.icon} size={24} />
                  </div>
                  <h3>{meta.label}</h3>
                  <ul className="subject-topics">
                    {items.slice(0, 3).map(m => (
                      <li key={m.id}>{m.title}</li>
                    ))}
                    {items.length > 3 && (
                      <li className="subject-more">+{items.length - 3} more</li>
                    )}
                  </ul>
                  <span className="subject-cta">
                    Practise
                    <Icon name="arrow-right" size={14} />
                  </span>
                </Link>
              )
            })}
          </div>
        )}
      </section>
    </div>
  )
}
