package ratelimit

import (
	"sync"
	"time"
)

type LoginGuard struct {
	mu sync.Mutex
	maxFail int
	blockFor time.Duration
	fails map[string]int
	blocked map[string]time.Time
}

type MsgLimiter struct {
	tokens float64
	max float64
	perSec float64
	last time.Time
}

func NewMsgLimiter(max int, perSec float64) *MsgLimiter {
	return &MsgLimiter{
		tokens: float64(max), 
		max:    float64(max),
		perSec: perSec,
		last:   time.Now(),
	}
}

func(l *MsgLimiter) Allow() bool{
	now := time.Now()

	l.tokens +=now.Sub(l.last).Seconds() * l.perSec
	if l.tokens > l.max{
		l.tokens = l.max
	}
	l.last = now
	if l.tokens < 1 {
		return false
	}

	l.tokens--
	return true
}

func NewLoginGuard(maxFail int, blockFor time.Duration) *LoginGuard {
	return &LoginGuard{
		maxFail : maxFail,
		blockFor : blockFor,
		fails : make(map[string]int),
		blocked : make(map[string]time.Time),
	}
}

func (g *LoginGuard) Allowed(ip string) bool{
	g.mu.Lock()
	defer g.mu.Unlock()

	until, ada := g.blocked[ip]

	if !ada{
		return true
	}
	if time.Now().After(until){
		delete(g.blocked, ip)
		return true
	}

	return false
}
func (g *LoginGuard) Failed(ip string) bool{
	g.mu.Lock()
	defer g.mu.Unlock()

	g.fails[ip]++
	if g.fails[ip] >= g.maxFail{
		g.blocked[ip] = time.Now().Add(g.blockFor)
		delete(g.fails, ip)
		return true
	}

	return	false
}

func (g *LoginGuard) Succeded(ip string){
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.fails, ip)
}