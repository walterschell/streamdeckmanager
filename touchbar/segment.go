package touchbar

import "github.com/walterschell/streamdeckmanager"

type Segment interface {
	// Returns the absolute pixels this segment occupies on the touchbar
	// Always returns upper-left x, upper-left y, lower-right x, lower-right y
	BoundsAbsolute() (x0, y0, x1, y1 int)
	Image() (streamdeckmanager.JpegImage, error)
}

type SegmentScreen struct {
	sd      streamdeckmanager.StreamDeck
	segment Segment
}

func (s *SegmentScreen) Update() error {
	img, err := s.segment.Image()
	if err != nil {
		return err
	}
	x, y, _, _ := s.segment.BoundsAbsolute()
	return s.sd.SetBarImageSegment(x, y, img)
}
