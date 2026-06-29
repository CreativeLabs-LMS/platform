const DB_NAME = 'maths-lms-offline'
const DB_VERSION = 1
const QUEUE_STORE = 'pending_answers'

interface PendingAnswer {
  id: string
  payload: Record<string, unknown>
  createdAt: number
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, DB_VERSION)
    req.onerror = () => reject(req.error)
    req.onsuccess = () => resolve(req.result)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(QUEUE_STORE)) {
        db.createObjectStore(QUEUE_STORE, { keyPath: 'id' })
      }
      if (!db.objectStoreNames.contains('cached_questions')) {
        db.createObjectStore('cached_questions', { keyPath: 'id' })
      }
    }
  })
}

export async function cacheQuestions(questions: { id: string; data: unknown }[]) {
  const db = await openDB()
  const tx = db.transaction('cached_questions', 'readwrite')
  const store = tx.objectStore('cached_questions')
  const keep = questions.slice(-10)
  for (const q of keep) {
    store.put({ id: q.id, data: q.data, cachedAt: Date.now() })
  }
  await new Promise<void>((res, rej) => {
    tx.oncomplete = () => res()
    tx.onerror = () => rej(tx.error)
  })
  db.close()
}

export async function queueOfflineAnswer(payload: Record<string, unknown>) {
  const db = await openDB()
  const tx = db.transaction(QUEUE_STORE, 'readwrite')
  tx.objectStore(QUEUE_STORE).put({
    id: crypto.randomUUID(),
    payload,
    createdAt: Date.now(),
  } satisfies PendingAnswer)
  await new Promise<void>((res, rej) => {
    tx.oncomplete = () => res()
    tx.onerror = () => rej(tx.error)
  })
  db.close()
}

export async function syncOfflineAnswers(
  submitFn: (payload: Record<string, unknown>) => Promise<unknown>
): Promise<number> {
  const db = await openDB()
  const tx = db.transaction(QUEUE_STORE, 'readonly')
  const items: PendingAnswer[] = await new Promise((res, rej) => {
    const req = tx.objectStore(QUEUE_STORE).getAll()
    req.onsuccess = () => res(req.result)
    req.onerror = () => rej(req.error)
  })
  db.close()

  let synced = 0
  for (const item of items) {
    try {
      await submitFn(item.payload)
      const db2 = await openDB()
      const tx2 = db2.transaction(QUEUE_STORE, 'readwrite')
      tx2.objectStore(QUEUE_STORE).delete(item.id)
      await new Promise<void>((res, rej) => {
        tx2.oncomplete = () => res()
        tx2.onerror = () => rej(tx2.error)
      })
      db2.close()
      synced++
    } catch {
      break
    }
  }
  return synced
}

export function isOnline(): boolean {
  return navigator.onLine
}
