package layouts

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
)

type MarginLayout struct {
	marginPercent float32
}

func NewMarginLayout(percent float32) (*MarginLayout, error) {
	if math.IsNaN(float64(percent)) || math.IsInf(float64(percent), 0) || percent < 0 || percent >= 0.5 {
		return nil, fmt.Errorf("margin percent must be finite and in the range [0, 0.5): %v", percent)
	}

	return &MarginLayout{marginPercent: percent}, nil
}

func (m *MarginLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}

	obj := objects[0]

	marginX := size.Width * m.marginPercent
	marginY := size.Height * m.marginPercent

	newSize := fyne.NewSize(
		size.Width-(marginX*2),
		size.Height-(marginY*2),
	)

	obj.Resize(newSize)
	obj.Move(fyne.NewPos(marginX, marginY))
}

func (m *MarginLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}

	min := objects[0].MinSize()
	return fyne.NewSize(
		min.Width/(1-(2*m.marginPercent)),
		min.Height/(1-(2*m.marginPercent)),
	)
}
