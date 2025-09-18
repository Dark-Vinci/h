package main

import "fmt"

func (s *StyleRule) Color(v string) *StyleRule {
	s.props["color"] = v
	return s
}

func (s *StyleRule) Background(v string) *StyleRule {
	s.props["background"] = v
	return s
}

func (s *StyleRule) Padding(v string) *StyleRule {
	s.props["padding"] = v
	return s
}

func (s *StyleRule) Margin(v string) *StyleRule {
	s.props["margin"] = v
	return s
}

func (s *StyleRule) BorderRadius(v string) *StyleRule {
	s.props["border-radius"] = v
	return s
}

func (s *StyleRule) Display(v string) *StyleRule {
	s.props["display"] = v
	return s
}

func (s *StyleRule) BorderColor(v string) *StyleRule {
	s.props["border-color"] = v

	return s
}

func (s *StyleRule) Opacity(v float32) *StyleRule {
	s.props["opacity"] = fmt.Sprintf("%v", v)
	return s
}

func (s *StyleRule) Width(v float32) *StyleRule {
	s.props["width"] = fmt.Sprintf("%v", v)
	return s
}

func (s *StyleRule) Height(v float32) *StyleRule {
	s.props["height"] = fmt.Sprintf("%v", v)
	return s
}

func (s *StyleRule) ZIndex(v string) *StyleRule {
	s.props["z-index"] = v
	return s
}

func (s *StyleRule) BgImage(v string) *StyleRule {
	s.props["background-image"] = v
	return s
}

func (s *StyleRule) BgColor(v string) *StyleRule {
	s.props["border"] = v
	return s
}

func (s *StyleRule) BgPosition(v string) *StyleRule {
	s.props["background-position"] = v
	return s
}

func (s *StyleRule) BgClip(v string) *StyleRule {
	s.props["background-clip"] = v
	return s
}

func (s *StyleRule) BgOrigin(v string) *StyleRule {
	s.props["background-origin"] = v
	return s
}

func (s *StyleRule) BgSize(v string) *StyleRule {
	s.props["background-size"] = v
	return s
}

func (s *StyleRule) Float(v string) *StyleRule {
	s.props["float"] = v
	return s
}

func (s *StyleRule) Top(v string) *StyleRule {
	s.props["top"] = v
	return s
}

func (s *StyleRule) Bottom(v string) *StyleRule {
	s.props["bottom"] = v
	return s
}

func (s *StyleRule) Right(v string) *StyleRule {
	s.props["right"] = v
	return s
}

func (s *StyleRule) Left(v string) *StyleRule {
	s.props["left"] = v
	return s
}

func (s *StyleRule) Inset(v string) *StyleRule {
	s.props["inset"] = v
	return s
}

func (s *StyleRule) InsetBlock(v string) *StyleRule {
	s.props["inset-block"] = v
	return s
}

func (s *StyleRule) InsetInline(v string) *StyleRule {
	s.props["inset-inline"] = v
	return s
}

func (s *StyleRule) OverFlow(v string) *StyleRule {
	s.props["overflow"] = v
	return s
}

func (s *StyleRule) OverFlowX(v string) *StyleRule {
	s.props["overflow-x"] = v
	return s
}

func (s *StyleRule) OverFlowY(v string) *StyleRule {
	s.props["overflow-y"] = v
	return s
}

func (s *StyleRule) Visibility(v string) *StyleRule {
	s.props["visibility"] = v
	return s
}

func (s *StyleRule) Clear() *StyleRule {
	s.props["clear"] = ""
	return s
}

func (s *StyleRule) MaxWidth(v string) *StyleRule {
	s.props["max-width"] = v
	return s
}

func (s *StyleRule) MaxHeight(v string) *StyleRule {
	s.props["max-height"] = v
	return s
}

func (s *StyleRule) MinWidth(v string) *StyleRule {
	s.props["min-width"] = v
	return s
}

func (s *StyleRule) MinHeight(v string) *StyleRule {
	s.props["min-height"] = v
	return s
}

func (s *StyleRule) AspectRatio(v string) *StyleRule {
	s.props["aspect-ratio"] = v
	return s
}
