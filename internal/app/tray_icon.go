package app

// Keep the warning visible even if the pool has already shut down.
func (v View) trayState() string {
	if v.RestoreWarning || (v.Color == 1 && !v.Active) {
		return "error"
	}
	switch v.Color {
	case 1:
		return "busy"
	case 2:
		return "on"
	default:
		return "off"
	}
}
