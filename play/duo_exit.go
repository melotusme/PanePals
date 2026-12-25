package play

import (
	"slices"
	"time"
)

var ExitActions = [...]int{Fly, Scoot, Garden, PaperPlane, SoapBubble, StarTrain, MagicHat}

func IsExit(kind int) bool { return slices.Contains(ExitActions[:], kind) }

const (
	ExitOccasional = iota
	ExitAlways
	ExitNever
)

// Only completed performances count toward occasional departures. Previews
// bypass this gate and never draw from the rotation.
type ExitSchedule struct {
	count int
	last  time.Time
}

func (s *ExitSchedule) Allow(frequency int, completed bool, now time.Time) bool {
	switch frequency {
	case ExitNever:
		return false
	case ExitAlways:
	default:
		if !completed {
			return false
		}
		s.count++
		if s.count < 4 || (!s.last.IsZero() && now.Sub(s.last) < 90*time.Second) {
			return false
		}
	}
	s.last = now
	s.count = 0
	return true
}

const (
	ExitRandom = iota
	ExitOff
	ExitFixed
)

// Exit actions belong to pack IDs, independent of the current casting order.
type DuoExit struct {
	Mode      int
	Frequency int
	Actions   map[string]int
}

func (d DuoExit) Action(id string) int {
	if kind := d.Actions[id]; IsExit(kind) {
		return kind
	}
	return Fly
}

func (d *DuoExit) Set(id string, kind int) {
	if d.Actions == nil {
		d.Actions = make(map[string]int)
	}
	d.Actions[id] = kind
	d.Mode = ExitFixed
}

func (d DuoExit) Next(cast Cast, first, second string, deck *Deck) *Stage {
	return d.NextVisible(cast, first, second, deck, nil)
}

func (d DuoExit) NextVisible(cast Cast, first, second string, deck *Deck, hidden Marks) *Stage {
	if len(cast) == 2 {
		switch d.Mode {
		case ExitOff:
			return nil
		case ExitFixed:
			return NewDuoExit(d.Action(first), d.Action(second), cast)
		}
	}
	i, ok := deck.Pick(len(ExitActions), func(i int) bool { return !hidden[ExitActions[i]] })
	if !ok {
		return nil
	}
	return New(ExitActions[i], cast)
}
