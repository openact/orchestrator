export interface Task {
  enabled: boolean
  id: string
  task_name: string
  app_path: string
  config_dir: string
  input_dir: string
  data_dir: string
  output_dir: string
  config_file: string
  input_file: string
  output_file: string
  task_file: string
  extra_args: string
  stage: number
  depends_on: string
  source: string
}

export interface TasklistEntry {
  path: string
  modTime: string
  error?: string
}

export interface ServerEvent {
  type: string
  data: Record<string, any>
  seq?: number
}

export interface LogLine {
  id: string
  text: string
  level: 'info' | 'error' | 'event'
}

export interface RunTask {
  id: string
  name: string
  stage: number
  status: string
  start: string
  end: string
  durationSecs: number
  error?: string
  appPath?: string
  params?: string
}

export interface RunRecord {
  id: string
  start: string
  end: string
  durationSecs: number
  tasklist: string
  logFile: string
  operator?: string
  total: number
  failed: number
  tasks: RunTask[]
}
