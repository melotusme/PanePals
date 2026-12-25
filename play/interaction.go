package play

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

// Stage codes share an activity across alternate cuts. Daily actions live in
// a separate range, so e.g. a wave cannot suppress the swing.
const DailyID = 200

// A review remembers the exact cut. Hiding covers all cuts in its family.
func Family(id int) int {
	if id >= DailyID {
		return id
	}
	return BaseScene(id)
}

type Marks map[int]bool

func (m *Marks) Toggle(id int) {
	if (*m)[id] {
		delete(*m, id)
		return
	}
	if *m == nil {
		*m = make(Marks)
	}
	(*m)[id] = true
}

func (m Marks) Daily(pool []int) (int, bool) {
	var available []int
	for _, k := range pool {
		if !m[DailyID+k] {
			available = append(available, k)
		}
	}
	if len(available) == 0 {
		return 0, false
	}
	return available[rand.IntN(len(available))], true
}

// Keep deck indices stable even when a menu changes the filter mid-round.
// At worst drain the old hand and inspect one complete new hand.
func (d *Deck) Pick(count int, allow func(int) bool) (int, bool) {
	for range len(d.remaining) + count {
		n := d.Draw(0, count)
		if allow(n) {
			return n, true
		}
	}
	return 0, false
}

const (
	PlaybackDefault = iota
	PlaybackOnce
	PlaybackRepeat
	PlaybackVariety
)

var PlaybackNames = [...]string{"沿用原方式", "只播一次", "单个动画循环", "不同动画各播一次"}
var TimeLimits = [...]int{0, 15, 30, 60, 180, 300, 600, 1800}
var Games = [...]int{Swing, Slide, Bounce, Dig, Castle, Kite, Hide, Bag, Badminton, Jianzi, Football, Taiji, Baji}

type Interaction struct {
	Mode     int
	Seconds  int
	Distance *int  `json:",omitempty"`
	Improve  Marks `json:",omitempty"`
	Hidden   Marks `json:",omitempty"`
}

func (p Interaction) ModeIndex() int {
	if p.Mode < 0 || p.Mode >= len(PlaybackNames) {
		return PlaybackDefault
	}
	return p.Mode
}
func (p Interaction) Limit() int {
	if slices.Contains(TimeLimits[:], p.Seconds) {
		return p.Seconds
	}
	return 0
}
func (p Interaction) Spacing() int {
	if p.Distance == nil {
		return 40
	}
	return min(100, max(0, *p.Distance))
}

// Only the width changes. Stage.origin uses that same width for the players
// and their contact points; leave the height, clock and centre untouched.
func CourtFrame(frame, bounds image.Rectangle, percent int) image.Rectangle {
	lo, hi := frame.Dy()*3/2, min(frame.Dy()*6, bounds.Dx())
	if hi < lo {
		return frame
	}
	w := lo + ((hi-lo)*max(0, min(100, percent))+50)/100
	x := max(bounds.Min.X, min(bounds.Max.X-w, frame.Min.X+frame.Dx()/2-w/2))
	return image.Rect(x, frame.Min.Y, x+w, frame.Max.Y)
}

func DragSpacing(frame, bounds image.Rectangle, start, dx int) int {
	span := min(frame.Dy()*6, bounds.Dx()) - frame.Dy()*3/2
	if span <= 0 {
		return start
	}
	return max(0, min(100, start+int(math.Round(200*float64(dx)/float64(span)))))
}

type Run struct {
	Loop      bool
	Deadline  time.Time
	remaining []int
}

func (p Interaction) Start(code int, pinned bool, now time.Time) Run {
	mode := p.ModeIndex()
	run := Run{Loop: mode == PlaybackRepeat || mode == PlaybackDefault && (pinned || p.Limit() > 0)}
	if p.Limit() > 0 {
		run.Deadline = now.Add(time.Duration(p.Limit()) * time.Second)
	}
	if mode == PlaybackVariety {
		for _, k := range append(Games[:], HighFive, Forehead) {
			if k != BaseScene(code) && !p.Hidden[k] {
				run.remaining = append(run.remaining, k)
			}
		}
		rand.Shuffle(len(run.remaining), func(i, j int) { run.remaining[i], run.remaining[j] = run.remaining[j], run.remaining[i] })
	}
	return run
}
func (r Run) Done(now time.Time) bool { return !r.Deadline.IsZero() && !now.Before(r.Deadline) }
func (r *Run) Next(now time.Time, hidden Marks) (int, bool) {
	for len(r.remaining) > 0 && !r.Done(now) {
		k := r.remaining[0]
		r.remaining = r.remaining[1:]
		if !hidden[k] {
			return k, true
		}
	}
	return 0, false
}
