package main

import (
	"fmt"
	"math"
	"math/rand"
	"path"
	"time"

	"github.com/tfriedel6/canvas"
	"github.com/tfriedel6/canvas/sdlcanvas"
)

/* ==============================
   CONFIG
============================== */

const (
	width  = 1200
	height = 800

	gridSize      = 20
	grassMax      = 5.0
	grassGrowRate = 0.01

	initialInsects = 200
	segmentLen     = 16.0
)

/* ==============================
   TYPES
============================== */

type GrassCell struct {
	energy float64
}

type Insect struct {
	x, y   float64
	vx, vy float64
	energy float64
}

type Segment struct {
	x, y  float64
	angle float64
}

type Leg struct {
	anchorIndex int
	phase       float64
	footX       float64
	footY       float64
}

type Lizard struct {
	spine  []Segment
	legs   []Leg
	energy float64
	angle  float64
	speed  float64
}

/* ==============================
   GLOBALS
============================== */

var (
	cv      *canvas.Canvas
	wnd     *sdlcanvas.Window
	grass   [][]GrassCell
	insects []Insect
	lizard  Lizard
)

/* ==============================
   INITIALIZATION
============================== */

func initGrass() {
	cols := width / gridSize
	rows := height / gridSize

	grass = make([][]GrassCell, cols)
	for i := range grass {
		grass[i] = make([]GrassCell, rows)
		for j := range grass[i] {
			grass[i][j].energy = rand.Float64() * grassMax
		}
	}
}

func initInsects() {
	insects = nil
	for i := 0; i < initialInsects; i++ {
		insects = append(insects, Insect{
			x:      rand.Float64() * width,
			y:      rand.Float64() * height,
			energy: 10,
		})
	}
}

func initLizard() {
	segmentCount := 25
	lizard.spine = make([]Segment, segmentCount)

	cx := float64(width / 2)
	cy := float64(height / 2)

	for i := 0; i < segmentCount; i++ {
		lizard.spine[i] = Segment{
			x: cx - float64(i)*segmentLen,
			y: cy,
		}
	}

	lizard.legs = []Leg{
		{anchorIndex: 6, phase: 0},
		{anchorIndex: 6, phase: math.Pi},
		{anchorIndex: 16, phase: math.Pi},
		{anchorIndex: 16, phase: 0},
	}

	lizard.energy = 200
	lizard.speed = 2
}

/* ==============================
   GRASS
============================== */

func updateGrass() {
	for i := range grass {
		for j := range grass[i] {
			grass[i][j].energy += grassGrowRate
			if grass[i][j].energy > grassMax {
				grass[i][j].energy = grassMax
			}
		}
	}
}

/* ==============================
   INSECTS
============================== */

func updateInsects() {
	for i := 0; i < len(insects); i++ {
		in := &insects[i]

		in.vx += (rand.Float64() - 0.5) * 0.5
		in.vy += (rand.Float64() - 0.5) * 0.5

		in.x += in.vx
		in.y += in.vy

		in.vx *= 0.9
		in.vy *= 0.9

		// Wrap
		if in.x < 0 {
			in.x = width
		}
		if in.x > width {
			in.x = 0
		}
		if in.y < 0 {
			in.y = height
		}
		if in.y > height {
			in.y = 0
		}

		// Eat grass
		gx := int(in.x) / gridSize
		gy := int(in.y) / gridSize

		if gx >= 0 && gx < len(grass) && gy >= 0 && gy < len(grass[0]) {
			cell := &grass[gx][gy]
			if cell.energy > 0.5 {
				cell.energy -= 0.5
				in.energy += 2
			}
		}

		in.energy -= 0.05

		// Reproduce
		if in.energy > 20 {
			in.energy *= 0.5
			insects = append(insects, Insect{
				x:      in.x,
				y:      in.y,
				energy: 10,
			})
		}

		// Die safely
		if in.energy <= 0 {
			insects = append(insects[:i], insects[i+1:]...)
			i--
		}
	}
}

/* ==============================
   LIZARD
============================== */

func updateLizard() {
	if len(lizard.spine) == 0 {
		return
	}

	head := &lizard.spine[0]
	lizard.energy -= 0.08

	// Hunt nearest insect
	var target *Insect
	minDist := math.MaxFloat64

	for i := range insects {
		d := math.Hypot(insects[i].x-head.x, insects[i].y-head.y)
		if d < minDist {
			minDist = d
			target = &insects[i]
		}
	}

	if target != nil {
		lizard.angle = math.Atan2(target.y-head.y, target.x-head.x)
	}

	head.x += math.Cos(lizard.angle) * lizard.speed
	head.y += math.Sin(lizard.angle) * lizard.speed

	// Eat insect
	for i := 0; i < len(insects); i++ {
		if math.Hypot(insects[i].x-head.x, insects[i].y-head.y) < 10 {
			insects = append(insects[:i], insects[i+1:]...)
			lizard.energy += 25
			break
		}
	}

	// Spine follow
	for i := 1; i < len(lizard.spine); i++ {
		prev := lizard.spine[i-1]
		curr := &lizard.spine[i]

		dx := prev.x - curr.x
		dy := prev.y - curr.y
		angle := math.Atan2(dy, dx)

		curr.angle = angle
		curr.x = prev.x - math.Cos(angle)*segmentLen
		curr.y = prev.y - math.Sin(angle)*segmentLen
	}

	// Legs stepping
	for i := range lizard.legs {
		leg := &lizard.legs[i]
		leg.phase += 0.1

		anchor := lizard.spine[leg.anchorIndex]

		side := 1.0
		if i%2 == 0 {
			side = -1
		}

		offsetAngle := anchor.angle + math.Pi/2*side

		leg.footX = anchor.x + math.Cos(offsetAngle)*20 + math.Cos(leg.phase)*6
		leg.footY = anchor.y + math.Sin(offsetAngle)*20 + math.Sin(leg.phase)*6
	}
}

/* ==============================
   DRAW
============================== */

func drawGrass() {
	for i := range grass {
		for j := range grass[i] {
			e := grass[i][j].energy
			if e > 0 {
				green := int(50 + e*40)
				cv.SetFillStyle(fmt.Sprintf("rgb(0,%d,0)", green))
				cv.FillRect(
					float64(i*gridSize),
					float64(j*gridSize),
					gridSize,
					gridSize)
			}
		}
	}
}

func drawInsects() {
	cv.SetFillStyle("#0084ff") // FIXED COLOR
	for _, in := range insects {
		cv.FillRect(in.x-2, in.y-2, 4, 4)
	}
}

func drawLizard() {
	cv.SetFillStyle("rgb(255, 0, 0)")
	for _, s := range lizard.spine {
		cv.FillRect(s.x-3, s.y-3, 6, 6)
	}

	cv.SetStrokeStyle("#ff0000")
	for _, leg := range lizard.legs {
		anchor := lizard.spine[leg.anchorIndex]
		cv.BeginPath()
		cv.MoveTo(anchor.x, anchor.y)
		cv.LineTo(leg.footX, leg.footY)
		cv.Stroke()
	}
}

/* ==============================
   MAIN
============================== */

func main() {
	rand.Seed(time.Now().UnixNano())

	var err error
	wnd, cv, err = sdlcanvas.CreateWindow(width, height, "Trophic Ecosystem")
	if err != nil {
		panic(err)
	}

	fontPath := path.Join("assets", "fonts", "montserrat.ttf")
	cv.SetFont(fontPath, 14)

	initGrass()
	initInsects()
	initLizard()

	wnd.MainLoop(func() {

		cv.SetFillStyle("#101418")
		cv.FillRect(0, 0, width, height)

		updateGrass()
		updateInsects()
		updateLizard()

		drawGrass()
		drawInsects()
		drawLizard()

		cv.SetFillStyle("#FFFFFF")
		cv.FillText(
			fmt.Sprintf("Insects: %d  Lizard Energy: %.1f",
				len(insects), lizard.energy),
			20, 20)
	})
}
