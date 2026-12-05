package nav

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTripFrom(t *testing.T) {
	n := tripFrom(map[string]any{
		"hasRoute":       true,
		"running":        true,
		"alongRoute":     true,
		"directionValid": true,
		"direction":      90.5,
		"icon":           "turn-right",
		"manDist":        "200 m",
		"manTime":        "30 s",
		"street":         "High Street",
		"narrative":      "Turn right onto High Street",
		"destDist":       "12 km",
		"destTime":       "18 min",
		"destEta":        "15:42",
		"progress":       int32(40),
		"roundaboutExit": int32(0),
	})
	if !n.OK || !n.HasRoute || !n.Running || !n.AlongRoute || !n.DirectionValid {
		t.Fatalf("%+v", n)
	}
	if n.Narrative != "Turn right onto High Street" || n.Street != "High Street" {
		t.Fatalf("text %+v", n)
	}
	if n.ManDist != "200 m" || n.ManTime != "30 s" || n.DestDist != "12 km" || n.DestTime != "18 min" || n.DestEta != "15:42" {
		t.Fatalf("dist %+v", n)
	}
	if n.Icon != "turn-right" || n.Progress != 40 || n.Direction != 90.5 {
		t.Fatalf("icon %+v", n)
	}
	exit := tripFrom(map[string]any{"hasRoute": true, "roundaboutExit": int32(2)})
	if !exit.OK || exit.RoundaboutExit != 2 {
		t.Fatalf("exit %+v", exit)
	}
	quoted := tripFrom(map[string]any{"narrative": "O'Brien"})
	if quoted.Narrative != "O'Brien" {
		t.Fatalf("quote %q", quoted.Narrative)
	}
}

func TestTripFromIdle(t *testing.T) {
	n := tripFrom(map[string]any{
		"hasRoute":  false,
		"destDist":  "-",
		"destTime":  "-",
		"manDist":   "-",
		"narrative": "",
	})
	if !n.OK || n.HasRoute || Plain(n.ManDist) != "" || Remain(n) != "" {
		t.Fatalf("%+v remain %q", n, Remain(n))
	}
}

func TestTripFromEmpty(t *testing.T) {
	n := tripFrom(nil)
	if n.OK || n.HasRoute {
		t.Fatalf("%+v", n)
	}
	n = tripFrom(map[string]any{})
	if n.OK || n.HasRoute {
		t.Fatalf("%+v", n)
	}
}

func TestMockAndNormalize(t *testing.T) {
	if Normalize("mock") != "mock" || Normalize("PureMaps") != "puremaps" || Normalize("") != "puremaps" || Normalize("nope") != "puremaps" {
		t.Fatalf("normalize %q %q", Normalize("PureMaps"), Normalize("nope"))
	}
	tr := Open("mock").Snapshot()
	if !tr.HasRoute || tr.Icon != "turn-right" || tr.ManDist != "200 m" || tr.Street != "High Street" {
		t.Fatalf("mock %+v", tr)
	}
	if tr.Narrative != "Turn right onto High Street" || Remain(tr) != "18 min · 12 km" {
		t.Fatalf("mock line %+v %q", tr, Remain(tr))
	}
}

func TestPollError(t *testing.T) {
	prevF, prevR := runFetch, runRoute
	t.Cleanup(func() {
		runFetch = prevF
		runRoute = prevR
	})
	runFetch = func(*pureSource) (Trip, error) { return Trip{}, errStub }
	runRoute = func(*pureSource) ([]Point, error) {
		t.Fatal("route fetched without a trip")
		return nil, errStub
	}
	s := &pureSource{stop: make(chan struct{})}
	s.poll()
	tr := s.Snapshot()
	if tr.Err != ErrNotRunning || tr.HasRoute {
		t.Fatalf("%+v", tr)
	}
	runFetch = func(*pureSource) (Trip, error) {
		return Trip{OK: true, HasRoute: true, Running: true, Street: "High Street"}, nil
	}
	runRoute = func(*pureSource) ([]Point, error) {
		return []Point{{Lat: 1.25, Lon: -2.5}, {Lat: 3.75, Lon: 4.5}}, nil
	}
	s.poll()
	tr = s.Snapshot()
	if tr.Err != "" || !tr.HasRoute || tr.Street != "High Street" || !tr.Running {
		t.Fatalf("after poll %+v", tr)
	}
	pts := s.Route()
	if len(pts) != 2 || pts[0].Lat != 1.25 || pts[0].Lon != -2.5 || pts[1].Lat != 3.75 || pts[1].Lon != 4.5 {
		t.Fatalf("route %+v", pts)
	}
	calls := 0
	runRoute = func(*pureSource) ([]Point, error) {
		calls++
		return nil, errStub
	}
	s.poll()
	if calls != 0 {
		t.Fatalf("refetched route %d", calls)
	}
	runFetch = func(*pureSource) (Trip, error) {
		return Trip{OK: true, HasRoute: false}, nil
	}
	s.poll()
	if s.Route() != nil {
		t.Fatal("route kept after clear")
	}
}

func TestRouteFrom(t *testing.T) {
	pts := routeFrom([]float64{10.5, -20.25, 10.6, -20.1, 48.14, 11.57})
	if len(pts) != 3 || pts[2].Lat != 48.14 || pts[2].Lon != 11.57 {
		t.Fatalf("%+v", pts)
	}
	nested := routeFrom([][]float64{{1.25, -2.5}, {3.75, 4.5}})
	if len(nested) != 2 || nested[0].Lat != 1.25 || nested[0].Lon != -2.5 || nested[1].Lat != 3.75 || nested[1].Lon != 4.5 {
		t.Fatalf("nested %+v", nested)
	}
	if routeFrom([]float64{1.0, 2.0, 3.0}) != nil && len(routeFrom([]float64{1.0, 2.0, 3.0})) != 1 {
		t.Fatal("odd tail")
	}
	odd := routeFrom([]float64{1.5, 2.5, 9})
	if len(odd) != 1 || odd[0].Lat != 1.5 || odd[0].Lon != 2.5 {
		t.Fatalf("odd %+v", odd)
	}
	short := routeFrom([][]float64{{1.5, 2.5}, {9}})
	if len(short) != 1 || short[0].Lat != 1.5 || short[0].Lon != 2.5 {
		t.Fatalf("short %+v", short)
	}
	if routeFrom([][]float64{}) != nil || routeFrom([]float64{}) != nil || routeFrom(nil) != nil {
		t.Fatal("empty route")
	}
}

func TestGlyphPathBothDirs(t *testing.T) {
	qml := t.TempDir()
	pm := t.TempDir()
	prev := GlyphDirs
	GlyphDirs = []string{qml, pm}
	t.Cleanup(func() { GlyphDirs = prev })

	if GlyphPath("") != "" || GlyphPath("../turn") != "" || GlyphPath("a/b") != "" {
		t.Fatal("unsafe name accepted")
	}
	if GlyphPath("turn-right") != "" {
		t.Fatal("missing icon found")
	}
	pmFile := filepath.Join(pm, "turn-right-white.svg")
	if err := os.WriteFile(pmFile, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := GlyphPath("turn-right"); got != pmFile {
		t.Fatalf("pm %q", got)
	}
	qmlFile := filepath.Join(qml, "turn-right-white.svg")
	if err := os.WriteFile(qmlFile, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := GlyphPath("turn-right"); got != qmlFile {
		t.Fatalf("qml wins %q", got)
	}
	plain := filepath.Join(pm, "flag.svg")
	if err := os.WriteFile(plain, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := GlyphPath("flag"); got != plain {
		t.Fatalf("plain %q", got)
	}
}

type errStubType struct{}

func (errStubType) Error() string { return "down" }

var errStub error = errStubType{}
