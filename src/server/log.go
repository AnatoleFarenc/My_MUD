package server

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// splitHandler routes INFO logs to out (stdout) and WARN/ERROR logs to errOut (stderr).
type splitHandler struct {
	info slog.Handler
	warn slog.Handler
}

func (h splitHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.info.Enabled(ctx, level) || h.warn.Enabled(ctx, level)
}

func (h splitHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelWarn {
		return h.warn.Handle(ctx, r)
	}
	return h.info.Handle(ctx, r)
}

func (h splitHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return splitHandler{info: h.info.WithAttrs(attrs), warn: h.warn.WithAttrs(attrs)}
}

func (h splitHandler) WithGroup(name string) slog.Handler {
	return splitHandler{info: h.info.WithGroup(name), warn: h.warn.WithGroup(name)}
}

// Logger wraps slog.Logger with consistent JSON fields for RFC 42TAP audit logs.
type Logger struct {
	*slog.Logger
}

// NewLogger creates a JSON structured logger (INFO -> out/stdout, WARN/ERROR -> errOut/stderr).
func NewLogger(out, errOut io.Writer) *Logger {
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	h := splitHandler{
		info: slog.NewJSONHandler(out, opts),
		warn: slog.NewJSONHandler(errOut, opts),
	}
	return &Logger{Logger: slog.New(h)}
}

func (l *Logger) Connect(ip string) {
	l.Info("client_connect", "ip", ip)
}

func (l *Logger) Disconnect(ip, player, reason string) {
	l.Info("client_disconnect", "ip", ip, "player", player, "reason", reason)
}

func (l *Logger) Command(ip, player, cmd, args string) {
	l.Info("command", "ip", ip, "player", player, "cmd", cmd, "args", args)
}

func (l *Logger) ResponseOK(ip, player, cmd, summary string) {
	l.Info("response", "ip", ip, "player", player, "cmd", cmd, "status", "OK", "detail", summary)
}

func (l *Logger) ResponseErr(ip, player, cmd string, perr *ProtoError) {
	if perr.Code >= 500 {
		l.Error("response", "ip", ip, "player", player, "cmd", cmd, "status", "ERR", "err_code", perr.Code, "err_msg", perr.Message)
		return
	}
	l.Warn("response", "ip", ip, "player", player, "cmd", cmd, "status", "ERR", "err_code", perr.Code, "err_msg", perr.Message)
}

func (l *Logger) WorldEvent(action, player, room, detail string) {
	l.Info("world_event", "action", action, "player", player, "room", room, "detail", detail)
}

func (l *Logger) QuestEvent(action, player, questID, detail string) {
	l.Info("quest_event", "action", action, "player", player, "quest_id", questID, "detail", detail)
}

func (l *Logger) Abuse(kind, ip, player, detail string) {
	l.Warn("abuse_detected", "kind", kind, "ip", ip, "player", player, "detail", detail)
}
