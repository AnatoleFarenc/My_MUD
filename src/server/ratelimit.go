package server

import (
	"fmt"
	"net"
	"time"
)

const (
	abuseLogInterval = time.Second
	ipLimiterMaxSize = 1024
	ipLimiterIdleTTL = time.Minute
)

// RateLimits configures per-IP connection, max concurrent connections, and per-client command/WALK token buckets.
// Zero or negative values disable the corresponding limiter.
type RateLimits struct {
	MaxConns   int
	ConnPerSec float64
	ConnBurst  int
	CmdPerSec  float64
	CmdBurst   int
	WalkPerSec float64
	WalkBurst  int
}

func DefaultRateLimits() RateLimits {
	return RateLimits{
		MaxConns:   256,
		ConnPerSec: 15,
		ConnBurst:  40,
		CmdPerSec:  20,
		CmdBurst:   30,
		WalkPerSec: 10,
		WalkBurst:  12,
	}
}

type tokenBucket struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newTokenBucket(rate float64, burst int, now time.Time) tokenBucket {
	return tokenBucket{
		rate:   rate,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   now,
	}
}

func (b *tokenBucket) allow(now time.Time) bool {
	if b.rate <= 0 || b.burst <= 0 {
		return true
	}
	if b.last.IsZero() {
		b.tokens = b.burst
		b.last = now
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = min(b.burst, b.tokens+elapsed*b.rate)
		b.last = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (s *Server) SetRateLimits(lim RateLimits) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limits = lim
}

func remoteHost(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

func (s *Server) allowConnLocked(remoteAddr string, now time.Time) bool {
	if s.limits.MaxConns > 0 && len(s.clients) >= s.limits.MaxConns {
		s.logConnAbuseLocked("max_connections", remoteAddr, fmt.Sprintf("active=%d", len(s.clients)), now)
		return false
	}
	if s.limits.ConnPerSec <= 0 || s.limits.ConnBurst <= 0 {
		return true
	}
	host := remoteHost(remoteAddr)
	b, ok := s.ipLimiters[host]
	if !ok {
		// shortcut: lazy prune when IP table exceeds 1024 entries; upgrade to LRU if exposed to wide DDoS.
		if len(s.ipLimiters) >= ipLimiterMaxSize {
			for k, v := range s.ipLimiters {
				if now.Sub(v.last) > ipLimiterIdleTTL {
					delete(s.ipLimiters, k)
				}
			}
		}
		tb := newTokenBucket(s.limits.ConnPerSec, s.limits.ConnBurst, now)
		b = &tb
		s.ipLimiters[host] = b
	}
	if b.allow(now) {
		return true
	}
	s.logConnAbuseLocked("rapid_connections", remoteAddr, "ip="+host, now)
	return false
}

func (s *Server) logConnAbuseLocked(kind, remoteAddr, detail string, now time.Time) {
	s.connDropped++
	if s.lastConnAbuseLog.IsZero() || now.Sub(s.lastConnAbuseLog) >= abuseLogInterval {
		s.log.Abuse(kind, remoteAddr, "", fmt.Sprintf("dropped=%d %s", s.connDropped, detail))
		s.connDropped = 0
		s.lastConnAbuseLog = now
	}
}

func (s *Server) allowCmdLocked(c *client, cmdName string, now time.Time) bool {
	if c.cmdLimiter.allow(now) {
		return true
	}
	c.cmdDropped++
	if c.lastCmdAbuseLog.IsZero() || now.Sub(c.lastCmdAbuseLog) >= abuseLogInterval {
		s.log.Abuse("command_flood", c.ip, c.username, fmt.Sprintf("dropped=%d cmd=%s", c.cmdDropped, cmdName))
		c.cmdDropped = 0
		c.lastCmdAbuseLog = now
	}
	c.enqueue(ErrRateLimited.Line())
	return false
}

func (s *Server) allowWalkLocked(c *client, now time.Time) bool {
	if c.walkLimiter.allow(now) {
		return true
	}
	c.walkDropped++
	if c.lastWalkAbuseLog.IsZero() || now.Sub(c.lastWalkAbuseLog) >= abuseLogInterval {
		s.log.Abuse("walk_flood", c.ip, c.username, fmt.Sprintf("dropped=%d", c.walkDropped))
		c.walkDropped = 0
		c.lastWalkAbuseLog = now
	}
	return false
}

func (s *Server) flushAbuseLogsLocked(c *client, username string) {
	if c.cmdDropped > 0 {
		s.log.Abuse("command_flood", c.ip, username, fmt.Sprintf("dropped=%d", c.cmdDropped))
		c.cmdDropped = 0
	}
	if c.walkDropped > 0 {
		s.log.Abuse("walk_flood", c.ip, username, fmt.Sprintf("dropped=%d", c.walkDropped))
		c.walkDropped = 0
	}
}
