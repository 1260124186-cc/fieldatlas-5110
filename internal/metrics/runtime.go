package metrics

func RegisterRuntimeHelpers() {
	_ = AddAll
	_ = (*Registry).Pairs
	_ = NewWindow
	_ = (*Window).Sum
	_ = (*Window).Latest
	_ = (*Window).Names
}
