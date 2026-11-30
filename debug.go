package main

import (
	"log"
	"sync"
	"time"

	"github.com/mrcyjanek/cargadgetd_app_maps/maplibre"
)

// dbgWatch is the once-a-second frame line. Still stages are printed from
// the maplibre thread when this is on.
type dbgWatch struct {
	mu                        sync.Mutex
	on                        bool
	start                     time.Time
	frames                    int
	total, step, blit, chrome time.Duration
	max                       time.Duration
	asked, published          int
}

func (s *drive) applyDebug(on bool) {
	s.dbg.mu.Lock()
	s.dbg.on = on
	s.dbg.start = time.Time{}
	s.dbg.frames = 0
	s.dbg.total = 0
	s.dbg.step = 0
	s.dbg.blit = 0
	s.dbg.chrome = 0
	s.dbg.max = 0
	s.dbg.asked = 0
	s.dbg.published = 0
	s.dbg.mu.Unlock()
	maplibre.SetDebug(on)
}

func (s *drive) setDebug(on bool) error {
	if err := patchDebug(on); err != nil {
		return err
	}
	s.applyDebug(on)
	return nil
}

func (s *drive) debugOn() bool {
	s.dbg.mu.Lock()
	on := s.dbg.on
	s.dbg.mu.Unlock()
	return on
}

func (s *drive) noteAsked() {
	s.dbg.mu.Lock()
	if s.dbg.on {
		s.dbg.asked++
	}
	s.dbg.mu.Unlock()
}

func (s *drive) notePublished() {
	s.dbg.mu.Lock()
	if s.dbg.on {
		s.dbg.published++
	}
	s.dbg.mu.Unlock()
}

func (s *drive) noteDraw(total, step, blit, chrome time.Duration) {
	s.dbg.mu.Lock()
	if !s.dbg.on {
		s.dbg.mu.Unlock()
		return
	}
	now := time.Now()
	if s.dbg.start.IsZero() {
		s.dbg.start = now
	}
	s.dbg.frames++
	s.dbg.total += total
	s.dbg.step += step
	s.dbg.blit += blit
	s.dbg.chrome += chrome
	if total > s.dbg.max {
		s.dbg.max = total
	}
	elapsed := now.Sub(s.dbg.start)
	if elapsed < time.Second {
		s.dbg.mu.Unlock()
		return
	}
	frames := s.dbg.frames
	sumTotal, sumStep, sumBlit, sumChrome := s.dbg.total, s.dbg.step, s.dbg.blit, s.dbg.chrome
	max := s.dbg.max
	asked, published := s.dbg.asked, s.dbg.published
	s.dbg.frames = 0
	s.dbg.total, s.dbg.step, s.dbg.blit, s.dbg.chrome = 0, 0, 0, 0
	s.dbg.max = 0
	s.dbg.asked, s.dbg.published = 0, 0
	s.dbg.start = now
	s.dbg.mu.Unlock()
	avg := func(d time.Duration) int64 {
		if frames < 1 {
			return 0
		}
		return (d / time.Duration(frames)).Milliseconds()
	}
	id := "vector"
	if eng := s.eng(); eng != nil {
		id = eng.ID()
	}
	rate := 0.0
	if elapsed > 0 {
		rate = float64(frames) / elapsed.Seconds()
	}
	log.Printf("maps: debug %s %.0f/s step %dms blit %dms chrome %dms total avg %dms max %dms asked %d published %d",
		id, rate, avg(sumStep), avg(sumBlit), avg(sumChrome), avg(sumTotal), max.Milliseconds(), asked, published)
}
