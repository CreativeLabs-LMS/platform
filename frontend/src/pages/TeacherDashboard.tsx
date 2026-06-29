import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { ClassOverviewRow, TeacherAlert } from '../types'
import { Icon } from '../components/Icon'
import './TeacherDashboard.css'
import './StaffPages.css'

type PupilOption = { id: string; display_name: string; class_name?: string }

export default function TeacherDashboard() {
  const { user, logout } = useAuth()
  const [overview, setOverview] = useState<ClassOverviewRow[]>([])
  const [alerts, setAlerts] = useState<TeacherAlert[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [assignOpen, setAssignOpen] = useState(false)
  const [assignSkill, setAssignSkill] = useState<{ key: string; title: string } | null>(null)
  const [pupils, setPupils] = useState<PupilOption[]>([])
  const [selectedPupils, setSelectedPupils] = useState<string[]>([])
  const [assigning, setAssigning] = useState(false)
  const [assignMsg, setAssignMsg] = useState('')

  useEffect(() => {
    const isHead = user?.role === 'headteacher'
    Promise.all([
      isHead ? api.getSchoolOverview() : api.getClassOverview(user?.class_name || undefined),
      api.getAlerts(),
    ])
      .then(([c, a]) => {
        setOverview(c.overview ?? [])
        setAlerts(a.alerts ?? [])
      })
      .catch(err => setError(err instanceof Error ? err.message : 'Failed to load dashboard'))
      .finally(() => setLoading(false))
  }, [user?.class_name, user?.role])

  const openAssign = async (key: string, title: string) => {
    setAssignSkill({ key, title })
    setAssignOpen(true)
    setSelectedPupils([])
    setAssignMsg('')
    try {
      const res = await api.listClassPupils(user?.role === 'teacher' ? user.class_name : undefined)
      setPupils(res.pupils)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load pupils')
    }
  }

  const submitAssign = async () => {
    if (!assignSkill || selectedPupils.length === 0) return
    setAssigning(true)
    setAssignMsg('')
    try {
      await Promise.all(selectedPupils.map(pid =>
        api.assignTopic({ pupil_id: pid, sub_skill_key: assignSkill.key })
      ))
      setAssignMsg(`Assigned to ${selectedPupils.length} pupil${selectedPupils.length !== 1 ? 's' : ''}`)
      setTimeout(() => setAssignOpen(false), 1200)
    } catch (err) {
      setAssignMsg(err instanceof Error ? err.message : 'Assign failed')
    } finally {
      setAssigning(false)
    }
  }

  const togglePupil = (id: string) =>
    setSelectedPupils(prev => prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id])

  const emsOf = (r: ClassOverviewRow) => r.school_avg_ems ?? r.class_avg_ems
  const avgEms = overview.length
    ? (overview.reduce((s, r) => s + emsOf(r), 0) / overview.length).toFixed(2)
    : null
  const struggling = overview.reduce((s, r) => s + r.struggling_count, 0)
  const mastered = overview.reduce((s, r) => s + r.mastered_count, 0)

  const showSenco = user?.role === 'senco' || user?.role === 'headteacher'

  return (
    <div className="teacher-dashboard page-shell">
      <header className="teacher-header">
        <div>
          <div className="teacher-title-row">
            <Icon name="users" size={22} className="teacher-title-icon" />
            <h1>{user?.role === 'headteacher' ? 'School Dashboard' : user?.role === 'senco' ? 'SENCO Dashboard' : 'Class Dashboard'}</h1>
          </div>
          <p className="teacher-subtitle">
            {user?.display_name} &nbsp;·&nbsp; {user?.class_name || 'All classes'}
          </p>
        </div>
        <div className="teacher-header-actions">
          {user?.role === 'headteacher' && (
            <Link to="/admin" className="btn-secondary">
              <Icon name="building" size={16} />
              School admin
            </Link>
          )}
          <button className="btn-secondary" onClick={logout}>
            <Icon name="log-out" size={16} />
            Sign out
          </button>
        </div>
      </header>

      <nav className="teacher-nav" aria-label="Staff tools">
        {showSenco && (
          <Link to="/staff/senco">
            <Icon name="settings" size={14} />
            SEND settings
          </Link>
        )}
        <Link to="/staff/interventions">
          <Icon name="users" size={14} />
          Interventions
        </Link>
        <Link to="/staff/marking">
          <Icon name="pencil" size={14} />
          Marking queue
        </Link>
      </nav>

      {error && (
        <div className="dash-error" role="alert">
          <Icon name="alert-triangle" size={16} />
          {error}
        </div>
      )}

      {!loading && overview.length > 0 && (
        <div className="teacher-stats grid-auto-sm" style={{ marginBottom: 24 }}>
          <div className="stat-card card">
            <div className="stat-icon stat-icon-primary">
              <Icon name="bar-chart" size={22} />
            </div>
            <div>
              <p className="stat-label">Class avg EMS</p>
              <p className="stat-value">{avgEms}</p>
            </div>
          </div>
          <div className="stat-card card">
            <div className="stat-icon stat-icon-warning">
              <Icon name="alert-triangle" size={22} />
            </div>
            <div>
              <p className="stat-label">Pupils struggling</p>
              <p className="stat-value">{struggling}</p>
            </div>
          </div>
          <div className="stat-card card">
            <div className="stat-icon stat-icon-success">
              <Icon name="trophy" size={22} />
            </div>
            <div>
              <p className="stat-label">Skills mastered</p>
              <p className="stat-value">{mastered}</p>
            </div>
          </div>
          <div className="stat-card card">
            <div className="stat-icon stat-icon-accent">
              <Icon name="bell" size={22} />
            </div>
            <div>
              <p className="stat-label">Active alerts</p>
              <p className="stat-value">{alerts.length}</p>
            </div>
          </div>
        </div>
      )}

      {alerts.length > 0 && (
        <section className="alerts-section card" style={{ marginBottom: 20 }}>
          <div className="section-header-row">
            <Icon name="alert-triangle" size={18} className="alerts-icon" />
            <h2>Needs Attention</h2>
            <span className="badge badge-warning">{alerts.length}</span>
          </div>
          <ul className="alerts-list">
            {alerts.map(a => (
              <li key={a.id} className="alert-item">
                <div className="alert-avatar">
                  <Icon name="user" size={16} />
                </div>
                <div className="alert-body">
                  <Link to={`/teacher/pupil/${a.pupil_id}`} className="alert-name">{a.pupil_name}</Link>
                  <p className="alert-message">{a.message}</p>
                </div>
                <Link to={`/teacher/pupil/${a.pupil_id}`} className="alert-action btn-secondary btn-sm">
                  View
                  <Icon name="arrow-right" size={13} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section className="card overview-section">
        <div className="section-header-row" style={{ marginBottom: 16 }}>
          <Icon name="grid" size={18} className="section-icon" />
          <h2>Sub-skill EMS Overview</h2>
        </div>
        {loading ? (
          <div className="dash-loading">
            <div className="btn-spinner" style={{ borderColor: 'var(--color-border)', borderTopColor: 'var(--color-primary)' }} />
            Loading class data…
          </div>
        ) : overview.length === 0 ? (
          <p className="empty-state">No class data yet — pupils need to complete some sessions first.</p>
        ) : (
          <div className="overview-table-wrap">
            <table className="overview-table">
              <thead>
                <tr>
                  <th>Sub-skill</th>
                  <th>Class Avg EMS</th>
                  <th>
                    <Icon name="alert-triangle" size={13} style={{ marginRight: 4 }} />
                    Struggling
                  </th>
                  <th>
                    <Icon name="check-circle" size={13} style={{ marginRight: 4 }} />
                    Mastered
                  </th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                {overview.map(row => {
                  const ems = emsOf(row)
                  return (
                  <tr key={row.sub_skill_key}>
                    <td className="skill-name-cell">{row.sub_skill_title || row.sub_skill_key}</td>
                    <td>
                      <div className="ems-cell">
                        <div className="ems-bar-wrap">
                          <div
                            className="ems-bar-fill"
                            style={{ width: `${ems * 100}%`, background: emsColor(ems) }}
                          />
                        </div>
                        <span className={`ems-value ${ems < 0.5 ? 'low' : ems >= 0.8 ? 'high' : ''}`}>
                          {ems.toFixed(2)}
                        </span>
                      </div>
                    </td>
                    <td>
                      {row.struggling_count > 0 ? (
                        <span className="badge badge-warning">{row.struggling_count} pupils</span>
                      ) : (
                        <span className="text-muted">—</span>
                      )}
                    </td>
                    <td>
                      {row.mastered_count > 0 ? (
                        <span className="badge badge-success">{row.mastered_count} pupils</span>
                      ) : (
                        <span className="text-muted">—</span>
                      )}
                    </td>
                    <td>
                      <button
                        type="button"
                        className="assign-link"
                        onClick={() => openAssign(row.sub_skill_key, row.sub_skill_title || row.sub_skill_key)}
                      >
                        Assign
                      </button>
                    </td>
                  </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {assignOpen && assignSkill && (
        <div className="assign-overlay" role="dialog" aria-modal="true" aria-labelledby="assign-title">
          <div className="assign-modal">
            <h2 id="assign-title">Assign topic</h2>
            <p className="assign-skill-name">{assignSkill.title}</p>
            {pupils.length === 0 ? (
              <p className="empty-state">No pupils available.</p>
            ) : (
              <ul className="assign-pupil-list">
                {pupils.map(p => (
                  <li key={p.id}>
                    <label>
                      <input
                        type="checkbox"
                        checked={selectedPupils.includes(p.id)}
                        onChange={() => togglePupil(p.id)}
                      />
                      {p.display_name} {p.class_name ? `(${p.class_name})` : ''}
                    </label>
                  </li>
                ))}
              </ul>
            )}
            {assignMsg && <p className={assignMsg.includes('Assigned') ? 'csv-result' : 'staff-error'}>{assignMsg}</p>}
            <div className="assign-modal-actions">
              <button className="btn-secondary" onClick={() => setAssignOpen(false)}>Cancel</button>
              <button
                className="btn-primary"
                disabled={assigning || selectedPupils.length === 0}
                onClick={submitAssign}
              >
                {assigning ? 'Assigning…' : `Assign (${selectedPupils.length})`}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function emsColor(ems: number) {
  if (ems < 0.4) return '#ef4444'
  if (ems < 0.6) return '#f59e0b'
  if (ems < 0.8) return '#7c3aed'
  return '#10b981'
}
