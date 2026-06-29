import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { api } from '../api/client'
import { SkillRating, MTCAssessment } from '../types'
import { MTCHeatMap, MTCResult } from '../components/MTCHeatMap'
import { MTCAssessmentPanel } from '../components/MTCAssessmentPanel'
import { normalizeMTCAssessment } from '../lib/mtc'
import { Icon } from '../components/Icon'
import './ProgressPage.css'

export default function ProgressPage() {
  const { user } = useAuth()
  const [skills, setSkills] = useState<SkillRating[]>([])
  const [badges, setBadges] = useState<{ sub_skill_key: string; title: string; earned_at: string }[]>([])
  const [mtcResults, setMtcResults] = useState<MTCResult[]>([])
  const [mtcAnalysis, setMtcAnalysis] = useState<MTCAssessment | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    Promise.all([api.getSkills(), api.getBadges(), api.getMTCProgress()])
      .then(([s, b, mtc]) => {
        setSkills(s.skills ?? [])
        setBadges(b.badges ?? [])
        if (mtc.latest_results?.length) {
          setMtcResults(mtc.latest_results.map(r => ({
            table: r.factor_a,
            multiplier: r.factor_b,
            correct: r.is_correct,
          })))
        }
        setMtcAnalysis(mtc.analysis ? normalizeMTCAssessment(mtc.analysis) : null)
      })
      .catch(err => setError(err instanceof Error ? err.message : 'Failed to load progress'))
      .finally(() => setLoading(false))
  }, [])

  const masteryStats = {
    mastered: skills.filter(s => s.mastery_level === 'Mastered').length,
    secure: skills.filter(s => s.mastery_level === 'Secure').length,
    developing: skills.filter(s => s.mastery_level === 'Developing').length,
  }

  const levelColor = (level: string) => {
    switch (level) {
      case 'Mastered': return 'var(--color-success)'
      case 'Secure': return 'var(--color-primary)'
      case 'Developing': return 'var(--color-warning)'
      default: return '#52525b'
    }
  }

  return (
    <div className="progress-page page-shell">
      <header className="progress-header">
        <div className="progress-header-left">
          <Link to="/" className="back-btn btn-secondary btn-sm">
            <Icon name="arrow-left" size={15} />
            Home
          </Link>
          <div>
            <h1>My Progress</h1>
            <p className="progress-subtitle">{user?.display_name} · Year {user?.year_group}</p>
          </div>
        </div>
      </header>

      {loading ? (
        <div className="progress-loading">
          <div className="loading-spinner" />
          Loading your progress…
        </div>
      ) : error ? (
        <div className="progress-error" role="alert">
          <Icon name="alert-triangle" size={16} />
          {error}
        </div>
      ) : (
        <>
          {/* Mastery summary */}
          {skills.length > 0 && (
            <div className="mastery-summary grid-auto-sm" style={{ marginBottom: 24 }}>
              <div className="mastery-stat card">
                <div className="mastery-icon" style={{ background: 'var(--color-success-light)', color: 'var(--color-success)' }}>
                  <Icon name="trophy" size={22} />
                </div>
                <div>
                  <p className="stat-label">Mastered</p>
                  <p className="stat-value" style={{ color: 'var(--color-success)' }}>{masteryStats.mastered}</p>
                </div>
              </div>
              <div className="mastery-stat card">
                <div className="mastery-icon" style={{ background: 'var(--color-primary-light)', color: 'var(--color-primary)' }}>
                  <Icon name="check-circle" size={22} />
                </div>
                <div>
                  <p className="stat-label">Secure</p>
                  <p className="stat-value" style={{ color: 'var(--color-primary)' }}>{masteryStats.secure}</p>
                </div>
              </div>
              <div className="mastery-stat card">
                <div className="mastery-icon" style={{ background: 'var(--color-warning-light)', color: 'var(--color-warning)' }}>
                  <Icon name="pencil" size={22} />
                </div>
                <div>
                  <p className="stat-label">Developing</p>
                  <p className="stat-value" style={{ color: 'var(--color-warning)' }}>{masteryStats.developing}</p>
                </div>
              </div>
              <div className="mastery-stat card">
                <div className="mastery-icon" style={{ background: '#fef3c7', color: '#b45309' }}>
                  <Icon name="award" size={22} />
                </div>
                <div>
                  <p className="stat-label">Badges</p>
                  <p className="stat-value" style={{ color: '#b45309' }}>{badges.length}</p>
                </div>
              </div>
            </div>
          )}

          {mtcResults.length > 0 && (
            <section className="card mtc-progress-section" style={{ marginBottom: 20 }}>
              <div className="section-header-row" style={{ marginBottom: 16 }}>
                <Icon name="zap" size={18} style={{ color: '#b45309' }} />
                <h2>Times Tables Check</h2>
              </div>
              <MTCHeatMap results={mtcResults} yearGroup={user?.year_group ?? 3} />
              {mtcAnalysis && <MTCAssessmentPanel analysis={mtcAnalysis} title="Your tables assessment" />}
            </section>
          )}

          <section className="card constellation-section" style={{ marginBottom: 20 }}>
            <div className="section-header-row" style={{ marginBottom: 16 }}>
              <Icon name="star-filled" size={18} style={{ color: '#d97706' }} />
              <h2>Constellation Map</h2>
              {badges.length > 0 && <span className="badge badge-warning">{badges.length} stars</span>}
            </div>
            <div className="constellation" aria-label="Star constellation of earned badges">
              {badges.length === 0 ? (
                <div className="constellation-empty">
                  <Icon name="star" size={32} />
                  <p>Complete sessions to earn stars!</p>
                </div>
              ) : (
                <>
                  {badges.map((b, i) => (
                    <div
                      key={b.sub_skill_key}
                      className="star-node"
                      style={{
                        left: `${10 + (i % 6) * 16}%`,
                        top: `${15 + Math.floor(i / 6) * 30}%`,
                      }}
                      title={b.title}
                      aria-label={b.title}
                    >
                      <Icon name="star-filled" size={22} />
                    </div>
                  ))}
                  {/* Connecting lines as SVG */}
                  <svg className="constellation-lines" aria-hidden="true">
                    {badges.slice(0, -1).map((_, i) => {
                      const x1 = `${10 + (i % 6) * 16 + 1}%`
                      const y1 = `${15 + Math.floor(i / 6) * 30 + 2}%`
                      const x2 = `${10 + ((i + 1) % 6) * 16 + 1}%`
                      const y2 = `${15 + Math.floor((i + 1) / 6) * 30 + 2}%`
                      return <line key={i} x1={x1} y1={y1} x2={x2} y2={y2} stroke="rgba(124,58,237,0.25)" strokeWidth="1.5" />
                    })}
                  </svg>
                </>
              )}
            </div>
          </section>

          <section className="card">
            <div className="section-header-row" style={{ marginBottom: 16 }}>
              <Icon name="layers" size={18} style={{ color: 'var(--color-primary)' }} />
              <h2>All Skills</h2>
              {skills.length > 0 && <span className="badge badge-primary">{skills.length} skills</span>}
            </div>
            {skills.length === 0 ? (
              <p className="empty-state">Start practising to see your skills here.</p>
            ) : (
              <ul className="skills-list">
                {skills.map(s => (
                  <li key={s.sub_skill_key} className="skill-item">
                    <div className="skill-info">
                      <span className="skill-title">{s.title || s.sub_skill_key}</span>
                      <span className="skill-level badge" style={{ background: `${levelColor(s.mastery_level)}22`, color: levelColor(s.mastery_level) }}>
                        {s.mastery_level === 'Mastered' && <Icon name="trophy" size={12} />}
                        {s.mastery_level === 'Secure' && <Icon name="check-circle" size={12} />}
                        {s.mastery_level === 'Developing' && <Icon name="pencil" size={12} />}
                        {s.mastery_level}
                      </span>
                    </div>
                    <div className="skill-bar">
                      <div
                        className="skill-fill"
                        style={{ width: `${(s.ems ?? 0) * 100}%`, background: levelColor(s.mastery_level) }}
                      />
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  )
}
