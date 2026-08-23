package domain

func CloneObservation(in Observation) Observation {
	out := in
	out.Tags = append([]string(nil), in.Tags...)
	return out
}
func CloneObservations(in []Observation) []Observation {
	out := make([]Observation, len(in))
	for i, v := range in {
		out[i] = CloneObservation(v)
	}
	return out
}
func HasTag(o Observation, want string) bool {
	for _, tag := range o.Tags {
		if tag == want {
			return true
		}
	}
	return false
}
func AddTag(o Observation, tag string) Observation {
	o.Tags = append(CloneObservation(o).Tags, tag)
	o.Tags = NormalizeTags(o.Tags)
	return o
}
func RemoveTag(o Observation, want string) Observation {
	out := CloneObservation(o)
	tags := out.Tags[:0]
	for _, tag := range out.Tags {
		if tag != want {
			tags = append(tags, tag)
		}
	}
	out.Tags = tags
	return out
}
func StatusName(s Status) string { return string(s) }
func IsTerminal(s Status) bool   { return s == StatusApproved }
func IsEditable(s Status) bool   { return s == StatusDraft }
