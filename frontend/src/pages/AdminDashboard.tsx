import { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { AdminUser, Classroom } from '../types'
import './AdminDashboard.css'
import './StaffPages.css'

type Tab = 'classrooms' | 'pupils' | 'teachers' | 'import'

const YEAR_OPTIONS = [1, 2, 3, 4, 5, 6]

export default function AdminDashboard() {
  const { user, logout } = useAuth()
  const [tab, setTab] = useState<Tab>('classrooms')
  const [classrooms, setClassrooms] = useState<Classroom[]>([])
  const [pupils, setPupils] = useState<AdminUser[]>([])
  const [teachers, setTeachers] = useState<AdminUser[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showForm, setShowForm] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [c, p, t] = await Promise.all([
        api.listClassrooms(),
        api.listAdminUsers('pupil'),
        api.listAdminUsers('teacher'),
      ])
      setClassrooms(c.classrooms)
      setPupils(p.users)
      setTeachers(t.users)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  return (
    <div className="admin-dashboard">
      <header className="admin-header">
        <div>
          <h1>School Admin</h1>
          <p>{user?.display_name} · Manage classrooms, pupils &amp; teachers</p>
        </div>
        <button className="btn-secondary" onClick={logout}>Sign out</button>
      </header>

      <nav className="admin-tabs">
        {(['classrooms', 'pupils', 'teachers', 'import'] as Tab[]).map(t => (
          <button
            key={t}
            className={`admin-tab ${tab === t ? 'active' : ''}`}
            onClick={() => { setTab(t); setShowForm(false) }}
          >
            {t === 'classrooms' ? 'Classrooms' : t === 'pupils' ? 'Pupils' : t === 'teachers' ? 'Teachers' : 'CSV import'}
          </button>
        ))}
      </nav>

      {error && <p className="admin-error">{error}</p>}

      <section className="card admin-section">
        <div className="admin-section-header">
          <h2>
            {tab === 'classrooms' ? 'Classrooms' : tab === 'pupils' ? 'Pupils' : tab === 'teachers' ? 'Teachers' : 'Bulk CSV import'}
          </h2>
          {tab !== 'import' && (
            <button className="btn-primary" onClick={() => setShowForm(v => !v)}>
              {showForm ? 'Cancel' : `Add ${tab === 'classrooms' ? 'classroom' : tab.slice(0, -1)}`}
            </button>
          )}
        </div>

        {showForm && tab === 'classrooms' && (
          <ClassroomForm teachers={teachers} onSaved={() => { setShowForm(false); load() }} />
        )}
        {showForm && tab === 'pupils' && (
          <PupilForm classrooms={classrooms} onSaved={() => { setShowForm(false); load() }} />
        )}
        {showForm && tab === 'teachers' && (
          <TeacherForm classrooms={classrooms} onSaved={() => { setShowForm(false); load() }} />
        )}

        {loading ? (
          <p>Loading...</p>
        ) : tab === 'import' ? (
          <CSVImportPanel />
        ) : tab === 'classrooms' ? (
          <ClassroomTable classrooms={classrooms} teachers={teachers} onChange={load} />
        ) : tab === 'pupils' ? (
          <UserTable users={pupils} classrooms={classrooms} kind="pupil" onChange={load} />
        ) : (
          <UserTable users={teachers} classrooms={classrooms} kind="teacher" onChange={load} />
        )}
      </section>
    </div>
  )
}

function CSVImportPanel() {
  const [file, setFile] = useState<File | null>(null)
  const [importing, setImporting] = useState(false)
  const [result, setResult] = useState('')
  const [err, setErr] = useState('')
  const [dragOver, setDragOver] = useState(false)
  const fileInputRef = { current: null as HTMLInputElement | null }

  const acceptFile = (f: File | undefined) => {
    if (f && (f.name.endsWith('.csv') || f.type === 'text/csv' || f.type === 'text/plain')) {
      setFile(f)
      setResult('')
      setErr('')
    }
  }

  const submit = async () => {
    if (!file) return
    setImporting(true)
    setErr('')
    setResult('')
    try {
      const form = new FormData()
      form.append('file', file)
      const res = await api.bulkImportCSV(form)
      setResult(`Successfully imported ${res.imported} user${res.imported !== 1 ? 's' : ''}.`)
      setFile(null)
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Import failed')
    } finally {
      setImporting(false)
    }
  }

  return (
    <div className="csv-import-panel">
      <div className="csv-import-layout">
        {/* Left: format reference */}
        <div className="csv-format-card">
          <h3 className="csv-format-title">CSV Format Reference</h3>
          <p className="csv-format-desc">
            Upload a CSV to bulk-create pupils and staff.<br />
            Existing usernames are skipped automatically.
          </p>
          <div className="csv-format-columns">
            {[
              { col: 'username', note: 'Unique login handle' },
              { col: 'display_name', note: 'Full name shown in app' },
              { col: 'role', note: 'pupil or teacher' },
              { col: 'year_group', note: '1–6 (pupils only)' },
              { col: 'class_name', note: 'Classroom name' },
              { col: 'pin', note: '6 digits (pupils only)' },
              { col: 'password', note: 'Text (teachers only)' },
            ].map(({ col, note }) => (
              <div key={col} className="csv-col-row">
                <code className="csv-col-name">{col}</code>
                <span className="csv-col-note">{note}</span>
              </div>
            ))}
          </div>
          <pre className="csv-example">
{`username,display_name,role,year_group,class_name,pin,password
alex.b,Alex Brown,pupil,4,Butterflies,123456,
j.smith,Jane Smith,teacher,,Butterflies,,teacher123`}
          </pre>
        </div>

        {/* Right: upload zone */}
        <div className="csv-upload-card">
          <h3 className="csv-format-title">Upload File</h3>

          <div
            className={`csv-drop-zone ${dragOver ? 'csv-drop-zone--over' : ''} ${file ? 'csv-drop-zone--ready' : ''}`}
            onDragOver={e => { e.preventDefault(); setDragOver(true) }}
            onDragLeave={() => setDragOver(false)}
            onDrop={e => { e.preventDefault(); setDragOver(false); acceptFile(e.dataTransfer.files[0]) }}
          >
            {file ? (
              <div className="csv-file-selected">
                <div className="csv-file-icon">📄</div>
                <div className="csv-file-info">
                  <span className="csv-file-name">{file.name}</span>
                  <span className="csv-file-size">{(file.size / 1024).toFixed(1)} KB</span>
                </div>
                <button
                  className="csv-file-remove btn-secondary btn-sm"
                  onClick={() => setFile(null)}
                  type="button"
                >
                  Remove
                </button>
              </div>
            ) : (
              <div className="csv-drop-prompt">
                <div className="csv-drop-icon">⬆</div>
                <p className="csv-drop-label">Drag &amp; drop your CSV here</p>
                <p className="csv-drop-sub">or click below to browse</p>
              </div>
            )}
          </div>

          <div className="csv-upload-actions">
            <label className="btn-secondary csv-browse-btn">
              Choose File
              <input
                ref={el => { fileInputRef.current = el }}
                type="file"
                accept=".csv,text/csv"
                className="csv-hidden-input"
                onChange={e => acceptFile(e.target.files?.[0])}
              />
            </label>
            <button
              className="btn-primary"
              type="button"
              disabled={!file || importing}
              onClick={submit}
            >
              {importing ? 'Importing…' : 'Import CSV'}
            </button>
          </div>

          {result && (
            <div className="csv-result-banner">
              <span className="csv-result-icon">✓</span>
              {result}
            </div>
          )}
          {err && <p className="admin-error">{err}</p>}
        </div>
      </div>
    </div>
  )
}

function ClassroomForm({ teachers, onSaved }: { teachers: AdminUser[]; onSaved: () => void }) {
  const [name, setName] = useState('')
  const [yearGroup, setYearGroup] = useState<number>(4)
  const [teacherId, setTeacherId] = useState('')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setErr('')
    try {
      await api.createClassroom({
        name: name.trim(),
        year_group: yearGroup,
        teacher_id: teacherId || undefined,
      })
      onSaved()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Save failed')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="admin-form" onSubmit={submit}>
      <label>Name<input className="input-field" value={name} onChange={e => setName(e.target.value)} required /></label>
      <label>Year group
        <select className="input-field" value={yearGroup} onChange={e => setYearGroup(Number(e.target.value))}>
          {YEAR_OPTIONS.map(y => <option key={y} value={y}>Year {y}</option>)}
        </select>
      </label>
      <label>Class teacher (optional)
        <select className="input-field" value={teacherId} onChange={e => setTeacherId(e.target.value)}>
          <option value="">— None —</option>
          {teachers.map(t => <option key={t.id} value={t.id}>{t.display_name}</option>)}
        </select>
      </label>
      {err && <p className="admin-error">{err}</p>}
      <button className="btn-primary" type="submit" disabled={saving}>Create classroom</button>
    </form>
  )
}

function PupilForm({ classrooms, onSaved }: { classrooms: Classroom[]; onSaved: () => void }) {
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [yearGroup, setYearGroup] = useState(4)
  const [className, setClassName] = useState('')
  const [pin, setPin] = useState('')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setErr('')
    try {
      await api.createUser({
        username: username.trim(),
        display_name: displayName.trim(),
        role: 'pupil',
        year_group: yearGroup,
        class_name: className || undefined,
        pin,
      })
      onSaved()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Save failed')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="admin-form" onSubmit={submit}>
      <label>Username<input className="input-field" value={username} onChange={e => setUsername(e.target.value)} required /></label>
      <label>Display name<input className="input-field" value={displayName} onChange={e => setDisplayName(e.target.value)} required /></label>
      <label>Year group
        <select className="input-field" value={yearGroup} onChange={e => setYearGroup(Number(e.target.value))}>
          {YEAR_OPTIONS.map(y => <option key={y} value={y}>Year {y}</option>)}
        </select>
      </label>
      <label>Class
        <select className="input-field" value={className} onChange={e => setClassName(e.target.value)}>
          <option value="">— None —</option>
          {classrooms.map(c => <option key={c.id} value={c.name}>{c.name}</option>)}
        </select>
      </label>
      <label>PIN (6 digits)<input className="input-field" inputMode="numeric" maxLength={6} value={pin} onChange={e => setPin(e.target.value)} required /></label>
      {err && <p className="admin-error">{err}</p>}
      <button className="btn-primary" type="submit" disabled={saving}>Add pupil</button>
    </form>
  )
}

function TeacherForm({ classrooms, onSaved }: { classrooms: Classroom[]; onSaved: () => void }) {
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [className, setClassName] = useState('')
  const [password, setPassword] = useState('')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setErr('')
    try {
      await api.createUser({
        username: username.trim(),
        display_name: displayName.trim(),
        role: 'teacher',
        class_name: className || undefined,
        password,
      })
      onSaved()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Save failed')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="admin-form" onSubmit={submit}>
      <label>Username<input className="input-field" value={username} onChange={e => setUsername(e.target.value)} required /></label>
      <label>Display name<input className="input-field" value={displayName} onChange={e => setDisplayName(e.target.value)} required /></label>
      <label>Class
        <select className="input-field" value={className} onChange={e => setClassName(e.target.value)}>
          <option value="">— None —</option>
          {classrooms.map(c => <option key={c.id} value={c.name}>{c.name}</option>)}
        </select>
      </label>
      <label>Password<input className="input-field" type="password" value={password} onChange={e => setPassword(e.target.value)} required /></label>
      {err && <p className="admin-error">{err}</p>}
      <button className="btn-primary" type="submit" disabled={saving}>Add teacher</button>
    </form>
  )
}

type SortDir = 'asc' | 'desc'

function SortTh({ label, active, dir, onSort }: { label: string; active: boolean; dir: SortDir; onSort: () => void }) {
  return (
    <th className={`sortable-th ${active ? 'sort-active' : ''}`} onClick={onSort}>
      {label}
      <span className="sort-arrow">{active ? (dir === 'asc' ? ' ↑' : ' ↓') : ' ↕'}</span>
    </th>
  )
}

function ClassroomTable({ classrooms, teachers, onChange }: { classrooms: Classroom[]; teachers: AdminUser[]; onChange: () => void }) {
  const [editing, setEditing] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [sortKey, setSortKey] = useState<'name' | 'year' | 'teacher' | 'pupils'>('name')
  const [sortDir, setSortDir] = useState<SortDir>('asc')

  const toggleSort = (key: typeof sortKey) => {
    if (sortKey === key) setSortDir(d => d === 'asc' ? 'desc' : 'asc')
    else { setSortKey(key); setSortDir('asc') }
  }

  const rows = classrooms
    .filter(c => {
      const q = search.toLowerCase()
      return !q || c.name.toLowerCase().includes(q) || (c.teacher_name ?? '').toLowerCase().includes(q)
    })
    .sort((a, b) => {
      let av: string | number, bv: string | number
      if (sortKey === 'name') { av = a.name; bv = b.name }
      else if (sortKey === 'year') { av = a.year_group ?? 0; bv = b.year_group ?? 0 }
      else if (sortKey === 'teacher') { av = a.teacher_name ?? ''; bv = b.teacher_name ?? '' }
      else { av = a.pupil_count; bv = b.pupil_count }
      return (av < bv ? -1 : av > bv ? 1 : 0) * (sortDir === 'asc' ? 1 : -1)
    })

  if (classrooms.length === 0) return <p className="admin-empty">No classrooms yet. Add one above.</p>

  return (
    <div>
      <div className="admin-table-toolbar">
        <input
          className="input-field input-sm admin-search"
          placeholder="Search classrooms…"
          value={search}
          onChange={e => setSearch(e.target.value)}
        />
        <span className="admin-table-count">{rows.length} of {classrooms.length}</span>
      </div>
      <div className="admin-table-wrap">
        <table className="admin-table">
          <thead>
            <tr>
              <SortTh label="Name" active={sortKey === 'name'} dir={sortDir} onSort={() => toggleSort('name')} />
              <SortTh label="Year" active={sortKey === 'year'} dir={sortDir} onSort={() => toggleSort('year')} />
              <SortTh label="Teacher" active={sortKey === 'teacher'} dir={sortDir} onSort={() => toggleSort('teacher')} />
              <SortTh label="Pupils" active={sortKey === 'pupils'} dir={sortDir} onSort={() => toggleSort('pupils')} />
              <th></th>
            </tr>
          </thead>
          <tbody>
            {rows.map(c => (
              <tr key={c.id}>
                {editing === c.id ? (
                  <ClassroomEditRow
                    classroom={c}
                    teachers={teachers}
                    onDone={() => { setEditing(null); onChange() }}
                    onCancel={() => setEditing(null)}
                  />
                ) : (
                  <>
                    <td>{c.name}</td>
                    <td>{c.year_group ?? '—'}</td>
                    <td>{c.teacher_name || '—'}</td>
                    <td>{c.pupil_count}</td>
                    <td className="admin-actions">
                      <button className="btn-secondary btn-sm" onClick={() => setEditing(c.id)}>Edit</button>
                      <button className="btn-secondary btn-sm btn-danger" onClick={async () => {
                        if (!confirm(`Delete classroom "${c.name}"?`)) return
                        try {
                          await api.deleteClassroom(c.id)
                          onChange()
                        } catch (e) {
                          alert(e instanceof Error ? e.message : 'Delete failed')
                        }
                      }}>Delete</button>
                    </td>
                  </>
                )}
              </tr>
            ))}
            {rows.length === 0 && (
              <tr><td colSpan={5} className="admin-empty">No results for "{search}"</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function ClassroomEditRow({ classroom, teachers, onDone, onCancel }: {
  classroom: Classroom
  teachers: AdminUser[]
  onDone: () => void
  onCancel: () => void
}) {
  const [name, setName] = useState(classroom.name)
  const [yearGroup, setYearGroup] = useState(classroom.year_group ?? 4)
  const [teacherId, setTeacherId] = useState(classroom.teacher_id ?? '')
  const [saving, setSaving] = useState(false)

  const save = async () => {
    setSaving(true)
    try {
      await api.updateClassroom(classroom.id, {
        name,
        year_group: yearGroup,
        teacher_id: teacherId,
      })
      onDone()
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Update failed')
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <td><input className="input-field input-sm" value={name} onChange={e => setName(e.target.value)} /></td>
      <td>
        <select className="input-field input-sm" value={yearGroup} onChange={e => setYearGroup(Number(e.target.value))}>
          {YEAR_OPTIONS.map(y => <option key={y} value={y}>{y}</option>)}
        </select>
      </td>
      <td>
        <select className="input-field input-sm" value={teacherId} onChange={e => setTeacherId(e.target.value)}>
          <option value="">— None —</option>
          {teachers.map(t => <option key={t.id} value={t.id}>{t.display_name}</option>)}
        </select>
      </td>
      <td>{classroom.pupil_count}</td>
      <td className="admin-actions">
        <button className="btn-primary btn-sm" onClick={save} disabled={saving}>Save</button>
        <button className="btn-secondary btn-sm" onClick={onCancel}>Cancel</button>
      </td>
    </>
  )
}

function UserTable({ users, classrooms, kind, onChange }: {
  users: AdminUser[]
  classrooms: Classroom[]
  kind: 'pupil' | 'teacher'
  onChange: () => void
}) {
  const [editing, setEditing] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [sortKey, setSortKey] = useState<'name' | 'username' | 'year' | 'class'>('name')
  const [sortDir, setSortDir] = useState<SortDir>('asc')

  const toggleSort = (key: typeof sortKey) => {
    if (sortKey === key) setSortDir(d => d === 'asc' ? 'desc' : 'asc')
    else { setSortKey(key); setSortDir('asc') }
  }

  const rows = users
    .filter(u => {
      const q = search.toLowerCase()
      return !q ||
        u.display_name.toLowerCase().includes(q) ||
        u.username.toLowerCase().includes(q) ||
        (u.class_name ?? '').toLowerCase().includes(q)
    })
    .sort((a, b) => {
      let av: string | number, bv: string | number
      if (sortKey === 'name') { av = a.display_name; bv = b.display_name }
      else if (sortKey === 'username') { av = a.username; bv = b.username }
      else if (sortKey === 'year') { av = a.year_group ?? 0; bv = b.year_group ?? 0 }
      else { av = a.class_name ?? ''; bv = b.class_name ?? '' }
      return (av < bv ? -1 : av > bv ? 1 : 0) * (sortDir === 'asc' ? 1 : -1)
    })

  if (users.length === 0) {
    return <p className="admin-empty">No {kind === 'pupil' ? 'pupils' : 'teachers'} yet. Add one above.</p>
  }

  return (
    <div>
      <div className="admin-table-toolbar">
        <input
          className="input-field input-sm admin-search"
          placeholder={`Search ${kind === 'pupil' ? 'pupils' : 'teachers'}…`}
          value={search}
          onChange={e => setSearch(e.target.value)}
        />
        <span className="admin-table-count">{rows.length} of {users.length}</span>
      </div>
      <div className="admin-table-wrap">
        <table className="admin-table">
          <thead>
            <tr>
              <SortTh label="Name" active={sortKey === 'name'} dir={sortDir} onSort={() => toggleSort('name')} />
              <SortTh label="Username" active={sortKey === 'username'} dir={sortDir} onSort={() => toggleSort('username')} />
              {kind === 'pupil' && <SortTh label="Year" active={sortKey === 'year'} dir={sortDir} onSort={() => toggleSort('year')} />}
              <SortTh label="Class" active={sortKey === 'class'} dir={sortDir} onSort={() => toggleSort('class')} />
              <th></th>
            </tr>
          </thead>
          <tbody>
            {rows.map(u => (
              <tr key={u.id}>
                {editing === u.id ? (
                  <UserEditRow user={u} classrooms={classrooms} kind={kind} onDone={() => { setEditing(null); onChange() }} onCancel={() => setEditing(null)} />
                ) : (
                  <>
                    <td>{u.display_name}</td>
                    <td>{u.username}</td>
                    {kind === 'pupil' && <td>{u.year_group ?? '—'}</td>}
                    <td>{u.class_name ?? '—'}</td>
                    <td className="admin-actions">
                      <button className="btn-secondary btn-sm" onClick={() => setEditing(u.id)}>Edit</button>
                      <button className="btn-secondary btn-sm btn-danger" onClick={async () => {
                        if (!confirm(`Delete ${u.display_name}? This removes all their data.`)) return
                        try {
                          await api.deleteUser(u.id)
                          onChange()
                        } catch (e) {
                          alert(e instanceof Error ? e.message : 'Delete failed')
                        }
                      }}>Delete</button>
                    </td>
                  </>
                )}
              </tr>
            ))}
            {rows.length === 0 && (
              <tr><td colSpan={kind === 'pupil' ? 5 : 4} className="admin-empty">No results for "{search}"</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function UserEditRow({ user, classrooms, kind, onDone, onCancel }: {
  user: AdminUser
  classrooms: Classroom[]
  kind: 'pupil' | 'teacher'
  onDone: () => void
  onCancel: () => void
}) {
  const [displayName, setDisplayName] = useState(user.display_name)
  const [yearGroup, setYearGroup] = useState(user.year_group ?? 4)
  const [className, setClassName] = useState(user.class_name ?? '')
  const [secret, setSecret] = useState('')
  const [saving, setSaving] = useState(false)

  const save = async () => {
    setSaving(true)
    try {
      await api.updateUser(user.id, {
        display_name: displayName,
        year_group: kind === 'pupil' ? yearGroup : undefined,
        class_name: className,
        pin: kind === 'pupil' && secret ? secret : undefined,
        password: kind === 'teacher' && secret ? secret : undefined,
      })
      onDone()
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Update failed')
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <td><input className="input-field input-sm" value={displayName} onChange={e => setDisplayName(e.target.value)} /></td>
      <td>{user.username}</td>
      {kind === 'pupil' && (
        <td>
          <select className="input-field input-sm" value={yearGroup} onChange={e => setYearGroup(Number(e.target.value))}>
            {YEAR_OPTIONS.map(y => <option key={y} value={y}>{y}</option>)}
          </select>
        </td>
      )}
      <td>
        <select className="input-field input-sm" value={className} onChange={e => setClassName(e.target.value)}>
          <option value="">— None —</option>
          {classrooms.map(c => <option key={c.id} value={c.name}>{c.name}</option>)}
        </select>
      </td>
      <td className="admin-actions">
        <input
          className="input-field input-sm"
          type="password"
          placeholder={kind === 'pupil' ? 'New PIN' : 'New password'}
          value={secret}
          onChange={e => setSecret(e.target.value)}
        />
        <button className="btn-primary btn-sm" onClick={save} disabled={saving}>Save</button>
        <button className="btn-secondary btn-sm" onClick={onCancel}>Cancel</button>
      </td>
    </>
  )
}
