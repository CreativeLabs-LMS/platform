const API = '/api/v1'

function token() {
  return localStorage.getItem('platform_token')
}

export async function platformLogin(username: string, password: string) {
  let res: Response
  try {
    res = await fetch(`${API}/platform/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    })
  } catch {
    throw new Error('Cannot reach API — is the backend deployed with platform routes? Try: curl http://localhost:PORT/api/v1/platform/health')
  }
  if (res.status === 404) {
    throw new Error('Platform API not found (404) — redeploy the backend image (make push-backend) and run migrations')
  }
  if (!res.ok) {
    const body = await res.json().catch(() => ({})) as { error?: string; code?: string }
    const msg = body.error || `Login failed (${res.status})`
    throw new Error(body.code ? `${msg} [${body.code}]` : msg)
  }
  return res.json() as Promise<{ token: string; admin: { id: string; username: string; display_name: string } }>
}

async function req<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  const t = token()
  if (t) headers.Authorization = `Bearer ${t}`
  const res = await fetch(`${API}${path}`, { ...options, headers })
  if (!res.ok) {
    const err = await res.json().catch(() => ({})) as { error?: string; code?: string }
    const msg = err.error || 'Request failed'
    throw new Error(err.code ? `${msg} [${err.code}]` : msg)
  }
  return res.json()
}

export type School = {
  id: string
  name: string
  slug?: string
  local_authority?: string
  urn?: string
  pupil_count: number
  staff_count: number
}

export type SchoolAdmin = {
  id: string
  username: string
  display_name: string
  role: string
}

export const api = {
  listSchools: () => req<{ schools: School[] }>('/platform/schools'),
  createSchool: (body: { name: string; slug: string; urn?: string; local_authority?: string }) =>
    req<{ id: string }>('/platform/schools', { method: 'POST', body: JSON.stringify(body) }),
  listAdmins: (schoolId: string) => req<{ admins: SchoolAdmin[] }>(`/platform/schools/${schoolId}/admins`),
  createAdmin: (schoolId: string, body: { username: string; display_name: string; password: string; role?: string }) =>
    req<{ id: string }>(`/platform/schools/${schoolId}/admins`, { method: 'POST', body: JSON.stringify(body) }),
}
