package nav

func tripFrom(d map[string]any) Trip {
	if len(d) == 0 {
		return Trip{}
	}
	return Trip{
		OK:             true,
		HasRoute:       asBool(d["hasRoute"]),
		Running:        asBool(d["running"]),
		AlongRoute:     asBool(d["alongRoute"]),
		Direction:      asFloat(d["direction"]),
		DirectionValid: asBool(d["directionValid"]),
		Icon:           asString(d["icon"]),
		ManDist:        asString(d["manDist"]),
		ManTime:        asString(d["manTime"]),
		Street:         asString(d["street"]),
		Narrative:      asString(d["narrative"]),
		DestDist:       asString(d["destDist"]),
		DestTime:       asString(d["destTime"]),
		DestEta:        asString(d["destEta"]),
		Progress:       asInt(d["progress"]),
		RoundaboutExit: asInt(d["roundaboutExit"]),
	}
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}

func asInt(v any) int {
	switch n := v.(type) {
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint32:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	default:
		return 0
	}
}

// routeFrom reads latitude/longitude pairs. Each point is its own
// two-double array. A trailing unpaired value is dropped.
func routeFrom(v any) []Point {
	switch x := v.(type) {
	case [][]float64:
		return pointsFromPairs(x)
	case []float64:
		return pointsFromFlat(x)
	default:
		return nil
	}
}

func pointsFromPairs(rows [][]float64) []Point {
	pts := make([]Point, 0, len(rows))
	for _, row := range rows {
		if len(row) < 2 {
			continue
		}
		pts = append(pts, Point{Lat: row[0], Lon: row[1]})
	}
	if len(pts) == 0 {
		return nil
	}
	return pts
}

func pointsFromFlat(vals []float64) []Point {
	pts := make([]Point, 0, len(vals)/2)
	for n := 0; n+1 < len(vals); n += 2 {
		pts = append(pts, Point{Lat: vals[n], Lon: vals[n+1]})
	}
	if len(pts) == 0 {
		return nil
	}
	return pts
}
