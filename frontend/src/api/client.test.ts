import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import { getStoredUser, setAuth, clearAuth } from './client'

describe('auth storage', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  afterEach(() => {
    localStorage.clear()
  })

  it('stores and retrieves user', () => {
    const user = {
      id: '1',
      school_id: '2',
      role: 'pupil' as const,
      username: 'alex.j',
      display_name: 'Alex',
    }
    setAuth('token-abc', user)
    expect(localStorage.getItem('token')).toBe('token-abc')
    expect(getStoredUser()?.display_name).toBe('Alex')
  })

  it('clearAuth removes credentials', () => {
    setAuth('t', { id: '1', school_id: '2', role: 'pupil', username: 'a', display_name: 'A' })
    clearAuth()
    expect(getStoredUser()).toBeNull()
    expect(localStorage.getItem('token')).toBeNull()
  })
})
