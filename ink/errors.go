package ink

import "fmt"

// StoryException is an error caused by the story content rather than by the
// way the runtime is being used, for example using an operator on a type that
// doesn't support it. It mirrors the exception of the same name in the
// reference runtimes.
type StoryException struct {
	Message string
}

// Error implements the error interface.
func (e *StoryException) Error() string {
	return e.Message
}

func storyErrorf(format string, args ...any) *StoryException {
	return &StoryException{Message: fmt.Sprintf(format, args...)}
}
