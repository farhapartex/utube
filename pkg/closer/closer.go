package closer

import "log/slog"

// Close runs closeFn and logs a failure instead of returning it, for use in defer during shutdown.
func Close(log *slog.Logger, name string, closeFn func() error) {
	if err := closeFn(); err != nil {
		log.Error("failed to close resource", "resource", name, "error", err)
	}
}
