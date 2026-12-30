package shared

import (
	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2"
)

// shrink lays its content out in the space a stack's other children leave,
// taking less when the content is shorter. Plain children are given room in
// order instead, so a tall one squeezes those after it.
type shrink struct{ giode.Element }

// Shrink lets el give up height before its siblings do.
func Shrink(el giode.Element) giode.Element { return shrink{el} }

func (s shrink) Layout(gtx giode.Context) giode.Dimensions {
	gtx.Constraints.Min.Y = 0
	return s.Element.Layout(gtx)
}

func (shrink) FlexWeight(axis layout.Axis) int {
	if axis == layout.Vertical {
		return 1
	}
	return 0
}

func (shrink) FlexPercent(layout.Axis) int { return 0 }
func (shrink) ZIndex() int                 { return 0 }
