const assert = require('node:assert/strict')
const fs = require('node:fs')
const Module = require('node:module')
const path = require('node:path')
const { test } = require('node:test')
const { parse, compileScript } = require('@vue/compiler-sfc')
const ts = require('typescript')
const { createRenderer, h, nextTick, reactive } = require('vue')

const filename = path.resolve(__dirname, '../src/components/TaskDetail.vue')
const { descriptor, errors } = parse(fs.readFileSync(filename, 'utf8'), { filename })
assert.deepEqual(errors, [])
const code = ts.transpileModule(compileScript(descriptor, { id: 'test' }).content, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
}).outputText

const renderer = createRenderer({
  patchProp() {}, insert() {}, remove() {}, setText() {}, setElementText() {},
  createElement: () => ({}), createText: () => ({}), createComment: () => ({}),
  parentNode: () => null, nextSibling: () => null,
})

function task(name = 'A') {
  return {
    enabled: true, stage: 0, id: 'T01', task_name: name, app_path: name + '.exe',
    depends_on: '', config_dir: '', input_dir: '', data_dir: '', output_dir: '',
    extra_args: '', config_file: '', input_file: '', output_file: '', source: name + '.csv',
  }
}

function editor(t, overrides = {}, apiOverrides = {}) {
  const compiled = new Module(filename, module)
  compiled.paths = Module._nodeModulePaths(path.dirname(filename))
  const originalRequire = compiled.require.bind(compiled)
  const api = {
    validatePath: async () => ({ ok: true, error: '' }),
    ...apiOverrides,
  }
  compiled.require = (id) => id === '../api' ? { api } : originalRequire(id)
  compiled._compile(code, filename)
  const component = compiled.exports.default
  const setup = component.setup
  let state
  component.setup = (props, context) => {
    state = setup(props, context)
    return () => null
  }
  const props = reactive({ task: task(), statuses: {}, disabled: false, draft: false, ...overrides })
  const saves = []
  const app = renderer.createApp({
    setup: () => () => h(component, { ...props, onSave: (...args) => saves.push(args) }),
  })
  app.mount({})
  let mounted = true
  const unmount = () => {
    if (mounted) app.unmount()
    mounted = false
  }
  t.after(unmount)
  return { state, props, saves, unmount }
}

async function waitForValidation(ready) {
  for (let i = 0; i < 20 && !ready(); i++) await new Promise(setImmediate)
  assert.ok(ready(), 'path validation did not start')
}

test('switching lists with the same task ID resets every form field', async (t) => {
  const first = task()
  first.config_dir = 'old-config'
  const { state, props, saves } = editor(t, { task: first })
  const second = task('B')
  delete second.config_dir
  props.task = second
  await nextTick()
  assert.equal(state.form.task_name, 'B')
  assert.equal(state.form.config_dir, '')
  assert.equal(state.form.source, 'B.csv')
  state.form.task_name = 'edited B'
  await state.onSave()
  assert.equal(saves.length, 1)
  assert.equal(saves[0][1].source, 'B.csv')
  assert.equal(saves[0][1].task_name, 'edited B')
})

test('undo or reload updates the form even when identity stays the same', async (t) => {
  const { state, props } = editor(t)
  state.form.task_name = 'unsaved'
  props.task = { ...props.task, task_name: 'restored' }
  await nextTick()
  assert.equal(state.form.task_name, 'restored')
  assert.equal(state.dirty.value, false)
})

test('refreshing identical task data preserves unsaved edits', async (t) => {
  const { state, props } = editor(t)
  state.form.task_name = 'unsaved'
  props.task = { ...props.task }
  await nextTick()
  assert.equal(state.form.task_name, 'unsaved')
  assert.equal(state.canSave.value, true)
})

test('disabled editor cannot save, including programmatic submission', async (t) => {
  const { state, saves } = editor(t, { disabled: true })
  state.form.task_name = 'edited during run'
  assert.equal(state.canSave.value, false)
  await state.onSave()
  assert.equal(saves.length, 0)
})

for (const change of ['task switch', 'run starts', 'unmount']) {
  test(`pending save is discarded when ${change}`, async (t) => {
    let finishValidation
    const { state, props, saves, unmount } = editor(t, {}, {
      validatePath: () => new Promise((resolve) => { finishValidation = resolve }),
    })
    state.form.task_name = 'edited'
    const pending = state.onSave()
    await waitForValidation(() => finishValidation)
    if (change === 'task switch') props.task = task('B')
    if (change === 'run starts') props.disabled = true
    if (change === 'unmount') unmount()
    await nextTick()
    finishValidation({ ok: true, error: '' })
    await pending
    assert.equal(saves.length, 0)
  })
}

test('validation failure is shown and never treated as success', async (t) => {
  const { state, saves } = editor(t, {}, {
    validatePath: async () => { throw new Error('offline') },
  })
  state.form.task_name = 'edited'
  await state.onSave()
  assert.equal(saves.length, 0)
  assert.match(state.fieldErrors.app_path, /offline/)
  assert.match(state.error.value, /Invalid paths/)
})

test('a late file picker result cannot update another task', async (t) => {
  let finishBrowse
  const { state, props } = editor(t, {}, {
    browseFile: () => new Promise((resolve) => { finishBrowse = resolve }),
  })
  const pending = state.browse({ key: 'app_path', label: 'App Path', kind: 'file' })
  props.task = task('B')
  await nextTick()
  finishBrowse({ path: 'old-selection.exe' })
  await pending
  assert.equal(state.form.app_path, 'B.exe')
})
