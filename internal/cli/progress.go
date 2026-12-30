package cli

import (
	"fmt"
	"time"
)

// progress reports on work that takes a while. On a terminal it shows a spinner beside
// the step being done, and ticks each off with its time. Elsewhere it prints title alone.
// Call step as each begins, and done once all are.
func (a *App) progress(title string) (step func(string), done func(ok bool)) {
	paint := a.errPaint()
	fmt.Fprintln(a.Err, paint.Bold(title))
	if !terminal(a.Err) {
		return func(string) {}, func(bool) {}
	}

	steps, finished := make(chan string), make(chan bool)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()

		const frames = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
		spinner, frame := []rune(frames), 0
		current, since := "", time.Now() // nothing, until the first step
		// \r goes to the start of the line, and \x1b[K clears it.
		end := func(mark string) {
			if current == "" {
				return
			}
			took := fmt.Sprintf("%.1fs", time.Since(since).Seconds())
			fmt.Fprintf(a.Err, "\r\x1b[K  %s %s %s\n", mark, current, paint.Dim(took))
		}
		for {
			select {
			case next := <-steps:
				if next != current {
					end(paint.Green("✓"))
					current, since = next, time.Now()
				}
			case ok := <-finished:
				if ok {
					end(paint.Green("✓"))
				} else {
					end(paint.Red("✗"))
				}
				return
			case <-tick.C:
				if current == "" {
					continue
				}
				frame = (frame + 1) % len(spinner)
				fmt.Fprintf(
					a.Err,
					"\r\x1b[K  %s %s %s",
					paint.Cyan(string(spinner[frame])),
					current,
					paint.Dim(fmt.Sprintf("%.0fs", time.Since(since).Seconds())),
				)
			}
		}
	}()

	return func(name string) { steps <- name }, func(ok bool) {
		finished <- ok
		<-stopped
	}
}
