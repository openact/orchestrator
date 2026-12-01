export interface Task {
  enabled: boolean
  id: string
  task_name: string
  description: string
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
