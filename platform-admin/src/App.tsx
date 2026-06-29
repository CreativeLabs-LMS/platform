import { useEffect, useState } from 'react'
import { api, platformLogin, School, SchoolAdmin } from './api'

export default function App() {
  const [authed, setAuthed] = useState(!!localStorage.getItem('platform_token'))
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [schools, setSchools] = useState<School[]>([])
  const [selected, setSelected] = useState<School | null>(null)
  const [admins, setAdmins] = useState<SchoolAdmin[]>([])
  const [showSchoolForm, setShowSchoolForm] = useState(false)
  const [showAdminForm, setShowAdminForm] = useState(false)

  const loadSchools = () => api.listSchools().then(r => setSchools(r.schools)).catch(e => setError(String(e.message)))

  useEffect(() => {
    if (authed) loadSchools()
  }, [authed])

  useEffect(() => {
    if (!selected) return
    api.listAdmins(selected.id).then(r => setAdmins(r.admins)).catch(e => setError(String(e.message)))
  }, [selected])

  const login = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    try {
      const res = await platformLogin(username, password)
      localStorage.setItem('platform_token', res.token)
      setAuthed(true)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed')
    }
  }

  const logout = () => {
    localStorage.removeItem('platform_token')
    setAuthed(false)
    setSelected(null)
  }

  if (!authed) {
    return (
      <div className="page center">
        <form className="card login" onSubmit={login}>
          <h1>Platform Admin</h1>
          <p className="muted">Internal SaaS console — not on public ingress</p>
          <label>Username<input value={username} onChange={e => setUsername(e.target.value)} required /></label>
          <label>Password<input type="password" value={password} onChange={e => setPassword(e.target.value)} required /></label>
          {error && <p className="error">{error}</p>}
          <button type="submit">Sign in</button>
        </form>
      </div>
    )
  }

  return (
    <div className="page">
      <header className="topbar">
        <h1>Platform Admin</h1>
        <button type="button" className="secondary" onClick={logout}>Sign out</button>
      </header>
      {error && <p className="error banner">{error}</p>}

      <div className="layout">
        <section className="card">
          <div className="row">
            <h2>Schools</h2>
            <button type="button" onClick={() => setShowSchoolForm(v => !v)}>{showSchoolForm ? 'Cancel' : 'Add school'}</button>
          </div>
          {showSchoolForm && <SchoolForm onCreated={() => { setShowSchoolForm(false); loadSchools() }} />}
          <ul className="list">
            {schools.map(s => (
              <li key={s.id}>
                <button type="button" className={selected?.id === s.id ? 'active' : ''} onClick={() => setSelected(s)}>
                  <strong>{s.name}</strong>
                  <span className="muted">{s.slug} · {s.pupil_count} pupils · {s.staff_count} staff</span>
                </button>
              </li>
            ))}
          </ul>
        </section>

        <section className="card">
          <h2>School admins</h2>
          {!selected ? (
            <p className="muted">Select a school</p>
          ) : (
            <>
              <p><strong>{selected.name}</strong></p>
              <div className="row">
                <button type="button" onClick={() => setShowAdminForm(v => !v)}>{showAdminForm ? 'Cancel' : 'Add IT admin'}</button>
              </div>
              {showAdminForm && (
                <AdminForm schoolId={selected.id} onCreated={() => {
                  setShowAdminForm(false)
                  api.listAdmins(selected.id).then(r => setAdmins(r.admins))
                }} />
              )}
              <ul className="list">
                {admins.map(a => (
                  <li key={a.id}>
                    <strong>{a.display_name}</strong>
                    <span className="muted">{a.username} · {a.role}</span>
                  </li>
                ))}
              </ul>
            </>
          )}
        </section>
      </div>
    </div>
  )
}

function SchoolForm({ onCreated }: { onCreated: () => void }) {
  const [name, setName] = useState('')
  const [slug, setSlug] = useState('')
  const [urn, setUrn] = useState('')
  const [la, setLa] = useState('')
  const [err, setErr] = useState('')

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await api.createSchool({ name, slug, urn: urn || undefined, local_authority: la || undefined })
      onCreated()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Failed')
    }
  }

  return (
    <form className="inline-form" onSubmit={submit}>
      <input placeholder="School name" value={name} onChange={e => setName(e.target.value)} required />
      <input placeholder="slug (e.g. oak-primary)" value={slug} onChange={e => setSlug(e.target.value)} required />
      <input placeholder="URN (optional)" value={urn} onChange={e => setUrn(e.target.value)} />
      <input placeholder="Local authority" value={la} onChange={e => setLa(e.target.value)} />
      {err && <span className="error">{err}</span>}
      <button type="submit">Create</button>
    </form>
  )
}

function AdminForm({ schoolId, onCreated }: { schoolId: string; onCreated: () => void }) {
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [err, setErr] = useState('')

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await api.createAdmin(schoolId, { username, display_name: displayName, password, role: 'it_admin' })
      onCreated()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Failed')
    }
  }

  return (
    <form className="inline-form" onSubmit={submit}>
      <input placeholder="Username" value={username} onChange={e => setUsername(e.target.value)} required />
      <input placeholder="Display name" value={displayName} onChange={e => setDisplayName(e.target.value)} required />
      <input type="password" placeholder="Password" value={password} onChange={e => setPassword(e.target.value)} required />
      {err && <span className="error">{err}</span>}
      <button type="submit">Create admin</button>
    </form>
  )
}
