import type { RunRecord, Task, TasklistEntry } from './types'

async function json<T>(url: string, init?: RequestInit): Promise<T> {
  const r = await fetch(url, init)
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  return r.json() as Promise<T>
}

async function text(url: string): Promise<string> {
  const r = await fetch(url)
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  return r.text()
}

function qs(params: Record<string, string>): string {
  const u = new URLSearchParams()
  for (const k of Object.keys(params)) {
    if (params[k]) u.set(k, params[k])
  }
  const s = u.toString()
  return s ? '?' + s : ''
}

export const api = {
  tasks: () => json<Task[]>('/api/tasks'),
  lists: () => json<{ active: string; lists: TasklistEntry[] }>('/api/lists'),
  state: () => json<{ running: boolean; error: string }>('/api/state'),
  run: (parallelism: number, failFast: boolean, ids?: string[]) => json<{ started: boolean; count: number }>('/api/run', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids, parallelism, failFast }),
  }),
  stop: () => json<{ stopping: boolean }>('/api/stop', { method: 'POST' }),
  shutdown: () => json<{ shuttingDown: boolean }>('/api/shutdown', {
    method: 'POST',
    headers: { 'X-Orchestrator-Client': 'web' },
  }),
  saveTasks: (tasks: Task[]) => json<{ status: string; count: number }>('/api/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(tasks),
  }),
  activate: (path: string) => json<{ path: string; count: number }>('/api/lists/activate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path }),
  }),
  remove: (path: string) => json<{ removed: boolean }>('/api/lists/remove?path=' + encodeURIComponent(path), {
    method: 'DELETE',
  }),
  browseFile: (title: string, initial?: string) => json<{ path: string }>('/api/browse-file' + qs({ title, initial: initial || '' })),
  browseDir: (title: string, initial?: string) => json<{ path: string }>('/api/browse-dir' + qs({ title, initial: initial || '' })),
  validatePath: (path: string, kind: 'dir' | 'file', mustExist = true) => json<{ ok: boolean; error: string }>('/api/validate-path' + qs({ path, kind, mustExist: mustExist ? '' : 'false' })),
  runs: () => json<RunRecord[]>('/api/runs'),
  runLog: (id: string) => text('/api/runs/log?id=' + encodeURIComponent(id)),
}
