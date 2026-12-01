package runner

import (
	"context"
	"io"
	"sort"
)

// RunStaged runs tasks grouped by ascending Stage. All tasks in a stage run
// concurrently (up to Options.Parallelism), and the next stage begins only
// after the whole previous stage finishes.
//
// onDone, if non-nil, is invoked exactly once per task, with its original
// index, as it completes (from a worker goroutine; it must be safe for
// concurrent use). onStage, if non-nil, is invoked before each stage begins,
// with that stage's number and original indices.
//
// With Options.FailFast, the first failure cancels the run and every task in
// later stages is marked skipped.
func RunStaged(ctx context.Context, tasks []Task, w func(id string) io.Writer, opts Options, onDone func(i int, r Result), onStage func(stage int, indices []int)) []Result {
	groups := make(map[int][]int)
	for i, t := range tasks {
		groups[t.Stage] = append(groups[t.Stage], i)
	}
	stages := make([]int, 0, len(groups))
	for s := range groups {
		stages = append(stages, s)
	}
	sort.Ints(stages)
	levels := make([][]int, len(stages))
	for i, s := range stages {
		levels[i] = groups[s]
	}
	var wrapped func(int, []int)
	if onStage != nil {
		wrapped = func(li int, indices []int) { onStage(stages[li], indices) }
	}
	return runLevels(ctx, tasks, w, opts, onDone, wrapped, levels)
}
