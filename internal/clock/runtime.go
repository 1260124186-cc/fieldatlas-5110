package clock

func RegisterRuntimeHelpers() {
	_ = Today
	_ = SameDay
	_ = NewSequence
	_ = (*Sequence).Peek
}
