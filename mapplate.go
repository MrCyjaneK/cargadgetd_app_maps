package main

import (
	"fmt"
	"image"
	"math"
	"sort"
	"time"
)

// The vector picture is a set of tile bitmaps, each painted once. A frame
// samples those bitmaps, so pan, heading, zoom, and tilt stay on the frame
// clock. The plate is rebuilt when the view walks off its tiles or a new
// tile arrives. A heading, a pitch, or a zoom fraction does not rebuild it.

const plateTileCap = 80

type mapPlate struct {
	// slots holds one bitmap per tile this plate knows about. A present nil
	// is a decoded-empty square and glitches. A missing key is looked up
	// through its parents.
	slots  map[tileKey]*image.RGBA
	z      int
	scale  float64 // tile bitmap pixels per world pixel
	capped bool
	built  bool
	gen    int
	stamp  string
}

// covers reports whether every corner of the screen lands on a tile this
// plate already has. Zooming in and turning stay covered while the ground
// under the screen is still in those tiles.
func (p *mapPlate) covers(cam mapCam, w, h int) bool {
	if p == nil || !p.built || !cam.has || w < 1 || h < 1 {
		return false
	}
	if p.z != cam.sampleZoom() || p.gen != liveAtlas.generation() {
		return false
	}
	inset := 4
	corners := [4][2]int{{inset, inset}, {w - 1 - inset, inset}, {inset, h - 1 - inset}, {w - 1 - inset, h - 1 - inset}}
	for _, c := range corners {
		sx, sy := c[0], c[1]
		if sx < 0 {
			sx = 0
		}
		if sy < 0 {
			sy = 0
		}
		wx, wy := cam.screenWorld(sx, sy, w, h, p.z)
		if _, _, _, _, ok := p.locate(wx, wy); !ok {
			return false
		}
	}
	return true
}

func plateStamp(cam mapCam, w, h int) string {
	z := cam.sampleZoom()
	cx, cy := worldPx(cam.lat, cam.lon, z)
	cell := float64(tilePx) / 4
	return fmt.Sprintf("osm|%s|%d|%d|%d|%dx%d|%d",
		currentScoutStyle(),
		z,
		int(math.Floor(cx/cell)),
		int(math.Floor(cy/cell)),
		w, h,
		liveAtlas.generation(),
	)
}

// plateTiles is the neighbourhood around the view, nearest first, capped
// so one plate cannot ask for the whole city.
func plateTiles(cam mapCam, w, h int) (z int, keys []tileKey, minX, minY, maxX, maxY float64) {
	z = cam.sampleZoom()
	if w < 1 || h < 1 || !cam.has {
		return z, nil, 0, 0, 0, 0
	}
	screen := math.Pow(2, cam.zoom-float64(z))
	if screen < 1e-6 {
		screen = 1
	}
	short := w
	if h < short {
		short = h
	}
	pad := int(float64(short) * 0.45)
	minPad := int(math.Ceil(96 * screen))
	if pad < minPad {
		pad = minPad
	}
	minX, minY = math.MaxFloat64, math.MaxFloat64
	maxX, maxY = -math.MaxFloat64, -math.MaxFloat64
	// A flat pad is a few screen pixels of slack. Pushing that same pad
	// through a pitched camera walks off the top toward the horizon and
	// the plate then shrinks to fit, which softens the car.
	corners := [4][2]int{{-pad, -pad}, {w - 1 + pad, -pad}, {-pad, h - 1 + pad}, {w - 1 + pad, h - 1 + pad}}
	if cam.pitch >= 1e-4 {
		corners = [4][2]int{{0, 0}, {w - 1, 0}, {0, h - 1}, {w - 1, h - 1}}
	}
	for _, c := range corners {
		wx, wy := cam.screenWorld(c[0], c[1], w, h, z)
		if wx < minX {
			minX = wx
		}
		if wy < minY {
			minY = wy
		}
		if wx > maxX {
			maxX = wx
		}
		if wy > maxY {
			maxY = wy
		}
	}
	if cam.pitch >= 1e-4 {
		margin := float64(pad) / screen
		minX -= margin
		minY -= margin
		maxX += margin
		maxY += margin
	}
	n := 1 << z
	minTX := int(math.Floor(minX / tilePx))
	minTY := int(math.Floor(minY / tilePx))
	maxTX := int(math.Floor(maxX / tilePx))
	maxTY := int(math.Floor(maxY / tilePx))
	tx0, tx1, okX := tileSpan(minTX, maxTX, n)
	ty0, ty1, okY := tileSpan(minTY, maxTY, n)
	if !okX || !okY {
		return z, nil, 0, 0, 0, 0
	}
	cx, cy := worldPx(cam.lat, cam.lon, z)
	type cand struct {
		k    tileKey
		dist float64
	}
	var cs []cand
	for ty := ty0; ty <= ty1; ty++ {
		for tx := tx0; tx <= tx1; tx++ {
			mx := (float64(tx) + 0.5) * tilePx
			my := (float64(ty) + 0.5) * tilePx
			dx, dy := mx-cx, my-cy
			cs = append(cs, cand{tileKey{z: z, x: tx, y: ty}, dx*dx + dy*dy})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].dist < cs[j].dist })
	if len(cs) > plateTileCap {
		cs = cs[:plateTileCap]
	}
	if len(cs) == 0 {
		return z, nil, 0, 0, 0, 0
	}
	minX, minY = math.MaxFloat64, math.MaxFloat64
	maxX, maxY = -math.MaxFloat64, -math.MaxFloat64
	keys = make([]tileKey, len(cs))
	for i, c := range cs {
		keys[i] = c.k
		x0 := float64(c.k.x) * tilePx
		y0 := float64(c.k.y) * tilePx
		x1 := x0 + tilePx
		y1 := y0 + tilePx
		if x0 < minX {
			minX = x0
		}
		if y0 < minY {
			minY = y0
		}
		if x1 > maxX {
			maxX = x1
		}
		if y1 > maxY {
			maxY = y1
		}
	}
	return z, keys, minX, minY, maxX, maxY
}

// renderPlate collects the tile bitmaps under the view. A tile with no
// geometry, including one that decoded empty, is a nil slot so the sampler
// can glitch that square alone. Heading and pitch are not baked in.
func renderPlate(cam mapCam, w, h int, geoms map[tileKey]*mapGeom) *mapPlate {
	z, keys, _, _, _, _ := plateTiles(cam, w, h)
	if len(keys) == 0 {
		return nil
	}
	p := &mapPlate{
		slots: map[tileKey]*image.RGBA{},
		z:     z,
		scale: float64(tileRasterPx) / float64(tilePx),
		built: true,
		gen:   liveAtlas.generation(),
	}
	for _, k := range tilesToPaint(keys, geoms) {
		p.slots[k] = tileBitmap(k, geoms[k])
	}
	for _, k := range keys {
		if plateCovered(k, geoms) {
			continue
		}
		if _, ok := p.slots[k]; ok {
			continue
		}
		p.slots[k] = nil
	}
	return p
}

// tileBitmap is the cached raster, or a fresh one when this plate was built
// from geometry the atlas has not painted yet.
func tileBitmap(k tileKey, g *mapGeom) *image.RGBA {
	if g == nil || g.blank() {
		return nil
	}
	if img, ok := liveAtlas.picture(k); ok && img != nil {
		return img
	}
	img := rasterizeGeom(g, tileRasterPx)
	liveAtlas.rememberPic(k, img)
	return img
}

// plateCovered is false when this square should glitch: the tile itself
// decoded empty, or nothing in its parent chain has geometry.
func plateCovered(k tileKey, geoms map[tileKey]*mapGeom) bool {
	if g, ok := geoms[k]; ok {
		return !g.blank()
	}
	for step := 1; step <= 6 && k.z-step >= 2; step++ {
		pk := tileKey{z: k.z - step, x: k.x >> step, y: k.y >> step}
		g, ok := geoms[pk]
		if !ok || g == nil {
			continue
		}
		return !g.blank()
	}
	return false
}

// samplePlate copies the tile bitmaps through the live camera. Opaque tile
// pixels are the map. Anything else — a blank tile, or a view that has left
// the plate — is a glitch pixel, so a missing square does not stay black.
func samplePlate(dst *image.RGBA, p *mapPlate, cam mapCam, now time.Time) {
	if dst == nil {
		return
	}
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return
	}
	if p == nil || !p.built || !cam.has {
		paintGlitchField(dst, now)
		return
	}
	tick := glitchTick(now)
	z := p.z
	cx, cy := worldPx(cam.lat, cam.lon, z)
	screen := math.Pow(2, cam.zoom-float64(z))
	if screen < 1e-6 {
		screen = 1
	}
	inv := 1 / screen
	sin, cos := math.Sincos(cam.heading * math.Pi / 180)
	flat := cam.pitch < 1e-4
	dwx := cos * inv
	dwy := sin * inv
	rx0 := -float64(w) / 2
	ry0 := -float64(h) * camAnchor
	wx0 := cx + (rx0*cos-ry0*sin)*inv
	wy0 := cy + (rx0*sin+ry0*cos)*inv
	rowDx := -sin * inv
	rowDy := cos * inv

	for sy := 0; sy < h; sy++ {
		wx, wy := wx0, wy0
		stepX, stepY := dwx, dwy
		if !flat {
			ry, xMul := rowMap(float64(sy), float64(h), cam.pitch)
			rx := -float64(w) / 2 * xMul
			step := xMul * inv
			stepX = cos * step
			stepY = sin * step
			wx = cx + (rx*cos-ry*sin)*inv
			wy = cy + (rx*sin+ry*cos)*inv
		}
		row := dst.Pix[dst.PixOffset(b.Min.X, b.Min.Y+sy):]
		for sx := 0; sx < w; sx++ {
			o := sx * 4
			if r, g, b, ok := p.sampleWorld(wx, wy, !flat); ok {
				row[o] = r
				row[o+1] = g
				row[o+2] = b
				row[o+3] = 255
			} else {
				c := glitchAt(sx, sy, w, tick)
				row[o] = c.R
				row[o+1] = c.G
				row[o+2] = c.B
				row[o+3] = 255
			}
			wx += stepX
			wy += stepY
		}
		if flat {
			wx0 += rowDx
			wy0 += rowDy
		}
	}
}

// sampleWorld reads the tile bitmap under a world pixel. smooth blends the
// four neighbours when the camera is pitched. A nil tile is a glitch.
func (p *mapPlate) sampleWorld(wx, wy float64, smooth bool) (byte, byte, byte, bool) {
	img, span, originX, originY, ok := p.locate(wx, wy)
	if !ok || img == nil {
		return 0, 0, 0, false
	}
	fx := (wx - originX) / span * float64(img.Bounds().Dx())
	fy := (wy - originY) / span * float64(img.Bounds().Dy())
	if smooth {
		if r, g, b, ok := plateBilinear(img.Pix, img.Stride, img.Bounds().Dx(), img.Bounds().Dy(), fx, fy); ok {
			return r, g, b, true
		}
	}
	ix, iy := floorPx(fx), floorPx(fy)
	if ix < 0 || iy < 0 || ix >= img.Bounds().Dx() || iy >= img.Bounds().Dy() {
		return 0, 0, 0, false
	}
	i := iy*img.Stride + ix*4
	if img.Pix[i+3] == 0 {
		return 0, 0, 0, false
	}
	return img.Pix[i], img.Pix[i+1], img.Pix[i+2], true
}

func (p *mapPlate) locate(wx, wy float64) (img *image.RGBA, span, originX, originY float64, ok bool) {
	if p == nil || !p.built {
		return nil, 0, 0, 0, false
	}
	tx := floorPx(wx / tilePx)
	ty := floorPx(wy / tilePx)
	if tx < 0 || ty < 0 {
		return nil, 0, 0, 0, false
	}
	z := p.z
	for step := 0; step <= 6 && z-step >= 2; step++ {
		pk := tileKey{z: z - step, x: tx >> step, y: ty >> step}
		img, known := p.slots[pk]
		if !known {
			continue
		}
		mul := math.Pow(2, float64(step))
		span = float64(tilePx) * mul
		return img, span, float64(pk.x) * span, float64(pk.y) * span, true
	}
	return nil, 0, 0, 0, false
}

// plateBilinear blends the four plate pixels around x, y. A transparent
// neighbour means this sample is a tile edge, and the caller keeps the
// nearest opaque pixel instead of mixing the map with a hole.
func plateBilinear(pp []byte, stride, pw, ph int, x, y float64) (byte, byte, byte, bool) {
	x0 := floorPx(x)
	y0 := floorPx(y)
	if x0 < 0 || y0 < 0 || x0 >= pw || y0 >= ph {
		return 0, 0, 0, false
	}
	x1, y1 := x0+1, y0+1
	fx := x - float64(x0)
	fy := y - float64(y0)
	if x1 >= pw {
		x1 = x0
		fx = 0
	}
	if y1 >= ph {
		y1 = y0
		fy = 0
	}
	i00 := y0*stride + x0*4
	i10 := y0*stride + x1*4
	i01 := y1*stride + x0*4
	i11 := y1*stride + x1*4
	if pp[i00+3] == 0 || pp[i10+3] == 0 || pp[i01+3] == 0 || pp[i11+3] == 0 {
		return 0, 0, 0, false
	}
	w00 := (1 - fx) * (1 - fy)
	w10 := fx * (1 - fy)
	w01 := (1 - fx) * fy
	w11 := fx * fy
	r := w00*float64(pp[i00]) + w10*float64(pp[i10]) + w01*float64(pp[i01]) + w11*float64(pp[i11])
	g := w00*float64(pp[i00+1]) + w10*float64(pp[i10+1]) + w01*float64(pp[i01+1]) + w11*float64(pp[i11+1])
	b := w00*float64(pp[i00+2]) + w10*float64(pp[i10+2]) + w01*float64(pp[i01+2]) + w11*float64(pp[i11+2])
	return byte(r + 0.5), byte(g + 0.5), byte(b + 0.5), true
}

func floorPx(v float64) int {
	i := int(v)
	if v < float64(i) {
		i--
	}
	return i
}
