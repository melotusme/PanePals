package play

import "image"

// On static pets ignore the transparent outer margin. For a solo performance,
// test a small neighbourhood against the displayed (possibly cropped) frame.
// In particular the empty part of a full-width court is not a drop target.
func Meets(guest, host image.Rectangle, pointer image.Point, frame *image.RGBA) bool {
	if host.Empty() || guest.Empty() {
		return false
	}
	centre := guest.Min.Add(guest.Size().Div(2))
	if frame == nil {
		inset := image.Pt(host.Dx()*17/100, host.Dy()*9/100)
		body := image.Rectangle{Min: host.Min.Add(inset), Max: host.Max.Sub(inset)}
		return centre.In(body) || pointer.In(body)
	}
	for _, at := range []image.Point{pointer, centre} {
		for dx := -2; dx <= 2; dx++ {
			for dy := -2; dy <= 2; dy++ {
				point := at.Add(image.Pt(guest.Dx()*dx/10, guest.Dy()*dy/10))
				if !point.In(host) {
					continue
				}
				offset := point.Sub(host.Min)
				x := frame.Rect.Min.X + offset.X*frame.Rect.Dx()/host.Dx()
				y := frame.Rect.Min.Y + offset.Y*frame.Rect.Dy()/host.Dy()
				if frame.RGBAAt(x, y).A >= 48 {
					return true
				}
			}
		}
	}
	return false
}
