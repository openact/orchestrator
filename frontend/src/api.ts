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

async function del(url: string): Promise<void> {
  const r = await fetch(url, { method: 'DELETE' })
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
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
  stopTask: (id: string) => json<{ stopping: boolean; id: string }>('/api/tasks/stop', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id }),
  }),
  shutdown: async () => {
    // The server tears down right after replying, so a 200 is enough; do not
    // parse the body (it may be truncated if the connection closes early).
    const r = await fetch('/api/shutdown', {
      method: 'POST',
      headers: { 'X-Orchestrator-Client': 'web' },
    })
    if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  },
  saveTasks: (tasks: Task[], path: string) => json<{ status: string; count: number }>('/api/tasks' + qs({ path }), {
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
  reloadList: () => json<{ path: string; count: number }>('/api/lists/reload', { method: 'POST' }),
  newList: (name: string) => json<{ path: string; count: number }>('/api/lists/new', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  }),
  readdList: (path: string) => json<{ path: string }>('/api/lists/readd', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path }),
  }),
  browseFile: (title: string, initial?: string) => json<{ path: string }>('/api/browse-file' + qs({ title, initial: initial || '' })),
  browseDir: (title: string, initial?: string) => json<{ path: string }>('/api/browse-dir' + qs({ title, initial: initial || '' })),
  validatePath: (path: string, kind: 'dir' | 'file', mustExist = true) => json<{ ok: boolean; error: string }>('/api/validate-path' + qs({ path, kind, mustExist: mustExist ? '' : 'false' })),
  runs: () => json<RunRecord[]>('/api/runs'),
  runLog: (id: string) => text('/api/runs/log?id=' + encodeURIComponent(id)),
  runDelete: (id: string) => del('/api/runs?id=' + encodeURIComponent(id)),
}
