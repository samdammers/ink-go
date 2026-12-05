package ink

// Tag is a legacy tag object that holds the whole text of a tag. Stories
// compiled by current versions of ink mark tags with BeginTag/EndTag control
// commands instead.
type Tag struct {
	BaseRuntimeObject
	Text string
}

// NewTag creates a new Tag.
func NewTag(text string) *Tag {
	return &Tag{Text: text}
}

// String returns a debug representation.
func (t *Tag) String() string {
	return "# " + t.Text
}
