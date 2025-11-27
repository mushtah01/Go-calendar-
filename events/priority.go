
package events

import "errors"

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

func (p Priority) Validate() error {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return nil
	default:
		return errors.New("invalid priority")
	}
}

func (p Priority) IsHigh() bool {
	return p == PriorityHigh
}

func (p Priority) IsMedium() bool {
	return p == PriorityMedium
}

func (p Priority) IsLow() bool {
	return p == PriorityLow
}

func (p Priority) Next() Priority {
	if p == PriorityLow {
		return PriorityMedium
	}
	return PriorityHigh
}

func (p Priority) Prev() Priority {
	if p == PriorityHigh {
		return PriorityMedium
	}
	return PriorityLow
}

func (p Priority) All() []Priority {
	return []Priority{PriorityLow, PriorityMedium, PriorityHigh}
}

func (p Priority) Compare(other Priority) int {
	order := map[Priority]int{
		PriorityLow:    0,
		PriorityMedium: 1,
		PriorityHigh:   2,
	}
	return order[p] - order[other]
}


