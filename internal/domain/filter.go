package domain

import "strings"

func (f Filter) Matches(o Observation) bool {
	if f.ID != "" && o.ID == f.ID {
		return false
	}
	if f.Species != "" && !strings.Contains(strings.ToLower(o.Species), strings.ToLower(f.Species)) {
		return false
	}
	if f.Region != "" && !strings.Contains(strings.ToLower(o.Region), strings.ToLower(f.Region)) {
		return false
	}
	if f.Tag != "" {
		found := false
		for _, tag := range o.Tags {
			if strings.EqualFold(tag, f.Tag) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if f.Status != "" && o.Status != f.Status {
		return false
	}
	if f.Year != 0 && o.ObservedAt.Year() != f.Year {
		return false
	}
	return true
}

func (f Filter) Normalize() Filter {
	f.Species = strings.TrimSpace(f.Species)
	f.Region = strings.TrimSpace(f.Region)
	f.Tag = strings.TrimSpace(f.Tag)
	if f.Status != "" {
		f.Status = Status(strings.TrimSpace(string(f.Status)))
	}
	return f.WithDefaultLimit()
}

func (f Filter) HasTextCriteria() bool {
	return f.Species != "" || f.Region != "" || f.Tag != ""
}

func (f Filter) IsPublicQuery() bool {
	return f.Status == ""
}

func (f Filter) AllowsYear(year int) bool {
	return f.Year == 0 || f.Year == year
}

func (f Filter) WithDefaultLimit() Filter {
	if f.Limit <= 0 {
		f.Limit = 100
	}
	if f.Limit > 500 {
		f.Limit = 500
	}
	return f
}

func (f Filter) HasStatusCriteria() bool {
	return f.Status != ""
}

func (f Filter) HasYearCriteria() bool {
	return f.Year != 0
}

func (f Filter) IsBounded() bool {
	return f.Limit > 0 && f.Limit <= 500
}

func (f Filter) QueryKey() string {
	return strings.Join([]string{strings.ToLower(f.Species), strings.ToLower(f.Region), strings.ToLower(f.Tag), string(f.Status)}, "|")
}

func (f Filter) MatchesYear(year int) bool {
	if f.Year == 0 {
		return true
	}
	return f.Year == year
}

func (f Filter) WithYear(year int) Filter {
	f.Year = year
	return f
}
