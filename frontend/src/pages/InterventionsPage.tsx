import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { Icon } from '../components/Icon'
import './StaffPages.css'

export default function InterventionsPage() {
  const { user } = useAuth()
  const [groups, setGroups] = useState<{ id: string; name: string; target_year_group?: number; sub_skill_keys: string[]; member_count: number }[]>([])
  const [pupils, setPupils] = useState<{ id: string; display_name: string; class_name?: string }[]>([])
  const [skills, setSkills] = useState<{ sub_skill_key: string; title: string }[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [yearGroup, setYearGroup] = useState<number | ''>('')
  const [selectedPupils, setSelectedPupils] = useState<string[]>([])
  const [selectedSkills, setSelectedSkills] = useState<string[]>([])
  const [saving, setSaving] = useState(false)

  const load = () => {
    setLoading(true)
    Promise.all([
      api.listInterventionGroups(),
      api.listClassPupils(user?.class_name || undefined),
      api.getModules(),
    ])
      .then(([g, p, m]) => {
        setGroups(g.groups)
        setPupils(p.pupils)
        setSkills(m.modules.map(mod => ({ sub_skill_key: mod.sub_skill_key, title: mod.title })))
      })
      .catch(err => setError(err instanceof Error ? err.message : 'Failed to load'))
      .finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [user?.class_name])

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim()) return
    setSaving(true)
    setError('')
    try {
      await api.createInterventionGroup({
        name: name.trim(),
        target_year_group: yearGroup === '' ? undefined : yearGroup,
        sub_skill_keys: selectedSkills,
        pupil_ids: selectedPupils,
      })
      setName('')
      setYearGroup('')
      setSelectedPupils([])
      setSelectedSkills([])
      setShowForm(false)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Create failed')
    } finally {
      setSaving(false)
    }
  }

  const togglePupil = (id: string) =>
    setSelectedPupils(prev => prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id])

  const toggleSkill = (key: string) =>
    setSelectedSkills(prev => prev.includes(key) ? prev.filter(x => x !== key) : [...prev, key])

  return (
    <div className="staff-page page-shell">
      <Link to="/" className="back-link btn-secondary btn-sm">
        <Icon name="arrow-left" size={15} />
        Dashboard
      </Link>

      <header className="staff-header">
        <div>
          <div className="staff-title-row">
            <Icon name="users" size={22} />
            <h1>Intervention Groups</h1>
          </div>
          <p className="staff-subtitle">Small-group targets for catch-up and stretch</p>
        </div>
        <div className="staff-header-actions">
          {(user?.role === 'senco' || user?.role === 'headteacher') && (
            <Link to="/staff/senco" className="btn-secondary">SEND settings</Link>
          )}
          <button className="btn-primary" onClick={() => setShowForm(v => !v)}>
            {showForm ? 'Cancel' : 'New group'}
          </button>
        </div>
      </header>

      {error && <div className="staff-error" role="alert">{error}</div>}

      {showForm && (
        <form className="card intervention-form" onSubmit={handleCreate}>
          <h2>Create intervention group</h2>
          <div className="form-row">
            <label>
              Group name
              <input value={name} onChange={e => setName(e.target.value)} required placeholder="e.g. Fractions catch-up" />
            </label>
            <label>
              Target year
              <select value={yearGroup} onChange={e => setYearGroup(e.target.value ? Number(e.target.value) : '')}>
                <option value="">Any</option>
                {[1, 2, 3, 4, 5, 6].map(y => <option key={y} value={y}>Year {y}</option>)}
              </select>
            </label>
          </div>

          <fieldset className="intervention-fieldset">
            <legend>Pupils</legend>
            <div className="checkbox-grid">
              {pupils.map(p => (
                <label key={p.id} className="checkbox-chip">
                  <input type="checkbox" checked={selectedPupils.includes(p.id)} onChange={() => togglePupil(p.id)} />
                  {p.display_name} ({p.class_name ?? '—'})
                </label>
              ))}
            </div>
          </fieldset>

          <fieldset className="intervention-fieldset">
            <legend>Focus sub-skills</legend>
            <div className="checkbox-grid">
              {skills.slice(0, 40).map(s => (
                <label key={s.sub_skill_key} className="checkbox-chip">
                  <input type="checkbox" checked={selectedSkills.includes(s.sub_skill_key)} onChange={() => toggleSkill(s.sub_skill_key)} />
                  {s.title}
                </label>
              ))}
            </div>
          </fieldset>

          <button type="submit" className="btn-primary" disabled={saving}>
            {saving ? 'Creating…' : 'Create group'}
          </button>
        </form>
      )}

      {loading ? (
        <div className="staff-loading">Loading groups…</div>
      ) : groups.length === 0 ? (
        <p className="empty-state">No intervention groups yet — create one to track small-group work.</p>
      ) : (
        <div className="intervention-list">
          {groups.map(g => (
            <article key={g.id} className="card intervention-card">
              <h3>{g.name}</h3>
              <p className="intervention-meta">
                {g.member_count} pupil{g.member_count !== 1 ? 's' : ''}
                {g.target_year_group ? ` · Year ${g.target_year_group}` : ''}
              </p>
              {g.sub_skill_keys?.length > 0 && (
                <ul className="skill-tags">
                  {g.sub_skill_keys.map(k => {
                    const title = skills.find(s => s.sub_skill_key === k)?.title ?? k
                    return <li key={k} className="badge">{title}</li>
                  })}
                </ul>
              )}
            </article>
          ))}
        </div>
      )}
    </div>
  )
}
