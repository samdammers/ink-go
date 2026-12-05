package ink

// CanPopThread returns true if there is more than one thread, and the story
// isn't in the middle of a function that was called from game code.
func (cs *CallStack) CanPopThread() bool {
	return len(cs.Threads) > 1 && !cs.ElementIsEvaluateFromGame()
}

// ElementIsEvaluateFromGame returns true if the current element is a function
// that was called from game code rather than from the story.
func (cs *CallStack) ElementIsEvaluateFromGame() bool {
	return cs.CurrentElement().Type == PushPopTypeFunctionEvaluationFromGame
}

// PopThread pops the current thread.
func (cs *CallStack) PopThread() {
	if cs.CanPopThread() {
		cs.Threads = cs.Threads[:len(cs.Threads)-1]
	}
}

// ForkThread returns a copy of the current thread with a new index, without
// adding it to the stack of threads. A choice keeps one, so that choosing it
// later continues from the place where the choice was generated.
func (cs *CallStack) ForkThread() *CallStackThread {
	forkedThread := cs.CurrentThread().Copy()
	cs.ThreadCounter++
	forkedThread.ThreadIndex = cs.ThreadCounter
	return forkedThread
}

// SetCurrentThread replaces all the threads with the given one.
func (cs *CallStack) SetCurrentThread(thread *CallStackThread) {
	cs.Threads = []*CallStackThread{thread}
}
