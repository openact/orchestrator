const assert = require('node:assert/strict')
const fs = require('node:fs')
const Module = require('node:module')
const path = require('node:path')
const { test } = require('node:test')
const ts = require('typescript')

function loadSource(relative, api) {
  const filename = path.resolve(__dirname, '../src', relative)
  const code = ts.transpileModule(fs.readFileSync(filename, 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const compiled = new Module(filename, module)
  compiled.paths = Module._nodeModulePaths(path.dirname(filename))
  const originalRequire = compiled.require.bind(compiled)
  compiled.require = (id) => id === './api' ? { api } : originalRequire(id)
  compiled._compile(code, filename)
  return compiled.exports
}

function workspace(t, entered, error) {
  const previousWindow = globalThis.window
  let promptCount = 0
  globalThis.window = { prompt: () => { promptCount++; return entered } }
  t.after(() => {
    if (previousWindow === undefined) delete globalThis.window
    else globalThis.window = previousWindow
  })
  let active = 'old.csv'
  const calls = []
  const api = {
    tasks: async () => [],
    lists: async () => ({ active, lists: [{ path: active }] }),
    state: async () => ({ running: false, error: '' }),
    saveTasks: async () => ({ status: 'saved' }),
    newList: async (name) => {
      calls.push(name)
      if (error) throw new Error(error)
      active = name + '.csv'
      return { path: active, count: 0 }
    },
  }
  const { useOrchestrator } = loadSource('useOrchestrator.ts', api)
  return { orch: useOrchestrator(), calls, promptCount: () => promptCount }
}

test('New asks for a name, creates the named tasklist and preserves list undo', async (t) => {
  const { orch, calls } = workspace(t, '  Quarterly plan  ')
  await orch.refresh()
  await orch.newList()
  assert.deepEqual(calls, ['Quarterly plan'])
  assert.equal(orch.activeList.value, 'Quarterly plan.csv')
  assert.equal(orch.canUndo.value, true)
})

test('cancel creates nothing and preserves task edits and undo', async (t) => {
  const { orch, calls } = workspace(t, null)
  await orch.refresh()
  orch.addTask({ id: 'local', task_name: 'local' })
  await orch.newList()
  assert.deepEqual(calls, [])
  assert.equal(orch.activeList.value, 'old.csv')
  assert.equal(orch.tasks.value.length, 1)
  assert.equal(orch.canUndoTask.value, true)
})

test('blank name is reported without creating a default tasklist', async (t) => {
  const { orch, calls } = workspace(t, '  ')
  await orch.newList()
  assert.deepEqual(calls, [])
  assert.match(orch.notice.value, /name is required/)
})

test('duplicate name is reported without changing the workspace or undo', async (t) => {
  const { orch, calls } = workspace(t, 'existing', 'file already exists')
  await orch.refresh()
  orch.addTask({ id: 'local', task_name: 'local' })
  await orch.newList()
  assert.deepEqual(calls, ['existing'])
  assert.equal(orch.activeList.value, 'old.csv')
  assert.equal(orch.canUndoTask.value, true)
  assert.match(orch.notice.value, /already exists/)
})

test('running tasks prevent a new-list prompt', async (t) => {
  const { orch, calls, promptCount } = workspace(t, 'named')
  orch.running.value = true
  await orch.newList()
  assert.equal(promptCount(), 0)
  assert.deepEqual(calls, [])
})

test('new-list API sends the name instead of a server-relative path', async (t) => {
  let request
  t.mock.method(globalThis, 'fetch', async (url, init) => {
    request = { url, init }
    return { ok: true, json: async () => ({ path: 'input/named.csv', count: 0 }) }
  })
  await loadSource('api.ts').api.newList('named')
  assert.equal(request.url, '/api/lists/new')
  assert.equal(request.init.method, 'POST')
  assert.deepEqual(JSON.parse(request.init.body), { name: 'named' })
})
