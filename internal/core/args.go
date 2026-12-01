package core

// BuildArgs constructs the CLI argument slice from a Task.
//
// ExtraArgs is split with quote-aware tokenization so values containing
// spaces survive (e.g. -path "C:\My Data\a.csv"). Explicit per-field flags
// are appended after ExtraArgs, so a dedicated field overrides a value that
// also appears in ExtraArgs.
func BuildArgs(t *Task) []string {
	var args []string
	if t.ExtraArgs != "" {
		args = append(args, splitArgs(t.ExtraArgs)...)
	}
	add := func(flag, val string) {
		if val != "" {
			args = append(args, flag, val)
		}
	}
	add("-config-dir", t.ConfigDir)
	add("-config-file", t.ConfigFile)
	add("-input-dir", t.InputDir)
	add("-data-dir", t.DataDir)
	add("-input-file", t.InputFile)
	add("-task-file", t.TaskFile)
	add("-output-dir", t.OutputDir)
	add("-output-file", t.OutputFile)
	return args
}

// splitArgs splits s into tokens, honoring double-quoted substrings.
// A doubled quote ("" ) inside a quoted section denotes a literal quote.
func splitArgs(s string) []string {
	var args []string
	var cur []rune
	runes := []rune(s)
	inQuote := false
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case c == '"':
			if inQuote && i+1 < len(runes) && runes[i+1] == '"' {
				cur = append(cur, '"')
				i++
			} else {
				inQuote = !inQuote
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if inQuote {
				cur = append(cur, c)
			} else if len(cur) > 0 {
				args = append(args, string(cur))
				cur = cur[:0]
			}
		default:
			cur = append(cur, c)
		}
	}
	if len(cur) > 0 {
		args = append(args, string(cur))
	}
	return args
}
