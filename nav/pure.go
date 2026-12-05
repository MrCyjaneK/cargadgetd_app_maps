package nav

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	pmDest    = "io.github.rinigus.PureMaps"
	pmPath    = "/io/github/rinigus/PureMaps/navigator"
	pmIface   = "io.github.rinigus.PureMaps.navigator"
	pmTimeout = 2500 * time.Millisecond
	pollEvery = time.Second
)

// Scalar properties only. The route array is fetched on its own, and not
// on this one-second poll: a long trip is hundreds of kilobytes.
var scalarProps = []string{
	"hasRoute", "running", "alongRoute", "directionValid",
	"icon", "manDist", "manTime", "street", "narrative",
	"destDist", "destTime", "destEta", "direction",
	"progress", "roundaboutExit",
}

const (
	routeEvery   = 10 * time.Second
	routeTimeout = 5 * time.Second
)

var (
	runFetch = func(s *pureSource) (Trip, error) { return s.fetchScalars() }
	runRoute = func(s *pureSource) ([]Point, error) { return s.fetchRoute() }
)

type pureSource struct {
	mu      sync.Mutex
	trip    Trip
	route   []Point
	routeAt time.Time
	conn    *dbus.Conn

	once sync.Once
	stop chan struct{}
	done chan struct{}
}

func openPureMaps() Source {
	s := &pureSource{
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go s.loop()
	return s
}

func (s *pureSource) loop() {
	defer close(s.done)
	s.poll()
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-tick.C:
			s.poll()
		}
	}
}

func (s *pureSource) poll() {
	select {
	case <-s.stop:
		return
	default:
	}
	trip, err := runFetch(s)
	if err != nil || !trip.OK {
		trip = Trip{Err: ErrNotRunning}
	}
	fetchPath := false
	s.mu.Lock()
	s.trip = trip
	if !trip.HasRoute {
		s.route = nil
		s.routeAt = time.Time{}
	} else if s.routeAt.IsZero() || time.Since(s.routeAt) >= routeEvery {
		s.routeAt = time.Now()
		fetchPath = true
	}
	s.mu.Unlock()
	if fetchPath {
		s.loadRoute()
	}
}

func (s *pureSource) loadRoute() {
	pts, err := runRoute(s)
	if err != nil {
		return
	}
	s.mu.Lock()
	if s.trip.HasRoute {
		s.route = pts
	}
	s.mu.Unlock()
}

func (s *pureSource) Route() []Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.route
}

func (s *pureSource) Snapshot() Trip {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.trip
}

func (s *pureSource) Close() {
	s.once.Do(func() { close(s.stop) })
	<-s.done
	s.mu.Lock()
	s.closeConn()
	s.mu.Unlock()
}

func (s *pureSource) fetchScalars() (Trip, error) {
	ctx, cancel := context.WithTimeout(context.Background(), pmTimeout)
	defer cancel()
	props := map[string]any{}
	var first error
	for _, name := range scalarProps {
		v, err := s.get(ctx, name)
		if err != nil {
			if first == nil {
				first = err
			}
			if ctx.Err() != nil {
				break
			}
			continue
		}
		props[name] = v.Value()
	}
	if len(props) == 0 {
		if first == nil {
			first = fmt.Errorf("no session bus")
		}
		return Trip{}, first
	}
	return tripFrom(props), nil
}

func (s *pureSource) fetchRoute() ([]Point, error) {
	ctx, cancel := context.WithTimeout(context.Background(), routeTimeout)
	defer cancel()
	v, err := s.get(ctx, "route")
	if err != nil {
		return nil, err
	}
	return routeFrom(v.Value()), nil
}

func (s *pureSource) get(ctx context.Context, name string) (dbus.Variant, error) {
	conn, err := s.dial()
	if err != nil {
		return dbus.Variant{}, err
	}
	var v dbus.Variant
	err = conn.Object(pmDest, dbus.ObjectPath(pmPath)).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, pmIface, name).Store(&v)
	if err != nil {
		if errors.Is(err, dbus.ErrClosed) {
			s.mu.Lock()
			if s.conn == conn {
				s.closeConn()
			}
			s.mu.Unlock()
		}
		return dbus.Variant{}, err
	}
	return v, nil
}

func (s *pureSource) dial() (*dbus.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil {
		return s.conn, nil
	}
	sock := sessionSocket()
	if sock == "" {
		return nil, fmt.Errorf("no session bus socket")
	}
	conn, err := dbus.Connect("unix:path=" + sock)
	if err != nil {
		return nil, err
	}
	s.conn = conn
	return conn, nil
}

func (s *pureSource) closeConn() {
	if s.conn == nil {
		return
	}
	s.conn.Close()
	s.conn = nil
}

// sessionSocket is the unix socket for the session bus. An address already
// in DBUS_SESSION_BUS_ADDRESS wins. Otherwise the usual Sailfish paths
// are tried, including the defaultuser uid 100000.
func sessionSocket() string {
	addr := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	if i := strings.Index(addr, "unix:path="); i >= 0 {
		rest := addr[i+len("unix:path="):]
		if c := strings.IndexByte(rest, ','); c >= 0 {
			rest = rest[:c]
		}
		if rest != "" {
			return rest
		}
	}
	candidates := []string{
		fmt.Sprintf("/run/user/%d/dbus/user_bus_socket", os.Getuid()),
		"/run/user/100000/dbus/user_bus_socket",
	}
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		candidates = append([]string{xdg + "/dbus/user_bus_socket"}, candidates...)
	}
	for _, sock := range candidates {
		if _, err := os.Stat(sock); err == nil {
			return sock
		}
	}
	return ""
}
