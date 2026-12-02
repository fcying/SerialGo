package ui

import (
	"github.com/egoist/mygo"
	"github.com/fcying/SerialGo/config"
)

const (
	mainWindowStateKey  = "main"
	curveWindowStateKey = "serial-plot"
)

func (s *controller) LoadWindowStates() (map[string]mygo.WindowState, error) {
	curve := s.settings.CurveWindow
	hasCurveState := curve.PositionSet && curve.Width > 0 && curve.Height > 0
	main := s.settings.Window
	if !main.PositionSet && !hasCurveState {
		return nil, nil
	}
	states := make(map[string]mygo.WindowState, 2)
	if main.PositionSet {
		states[mainWindowStateKey] = windowStateFromGeometry(normalizeWindowGeometry(main))
	}
	if hasCurveState {
		curve.Width, curve.Height = curveWindowSize(curve.Width, curve.Height)
		states[curveWindowStateKey] = windowStateFromGeometry(curve)
	}
	return states, nil
}

func windowStateFromGeometry(geometry config.WindowSettings) mygo.WindowState {
	return mygo.WindowState{
		X: geometry.X, Y: geometry.Y,
		Width: geometry.Width, Height: geometry.Height,
		Maximized: geometry.Maximized,
		PixelX:    geometry.PixelX, PixelY: geometry.PixelY,
		PixelWidth: geometry.PixelWidth, PixelHeight: geometry.PixelHeight,
	}
}

func windowGeometryFromState(state mygo.WindowState) config.WindowSettings {
	return config.WindowSettings{
		X: state.X, Y: state.Y, Width: state.Width, Height: state.Height,
		PixelX: state.PixelX, PixelY: state.PixelY, PixelWidth: state.PixelWidth, PixelHeight: state.PixelHeight,
		Maximized: state.Maximized, PositionSet: true,
	}
}

func (s *controller) SaveWindowStates(states map[string]mygo.WindowState) error {
	// Closing the plot can also supply a snapshot of the still-open main
	// window. Apply the main state only after Run returns.
	s.windowState, s.hasWindowState = states[mainWindowStateKey]
	state, ok := states[curveWindowStateKey]
	if ok && state.Width > 0 && state.Height > 0 {
		s.app.SetCurveWindowGeometry(windowGeometryFromState(state))
	}
	return nil
}

func (s *controller) syncWindowState() {
	if !s.hasWindowState {
		return
	}
	state := s.windowState
	if !s.windowGeometry.PositionSet || state.Width <= 0 || state.Height <= 0 {
		s.windowGeometry.Maximized = state.Maximized
		return
	}
	s.windowGeometry = windowGeometryFromState(state)
}
