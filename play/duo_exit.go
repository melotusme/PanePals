package play

const (
	ExitRandom = iota
	ExitOff
	ExitFixed
)

// Exit actions belong to pack IDs, independent of the current casting order.
type DuoExit struct {
	Mode    int
	Actions map[string]int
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
	if len(cast) == 2 {
		switch d.Mode {
		case ExitOff:
			return nil
		case ExitFixed:
			return NewDuoExit(d.Action(first), d.Action(second), cast)
		}
	}
	return New(deck.Draw(Fly, Garden+1), cast)
}
