package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//         y |  / z
//           | /
//   (0,0,0) |/_______ x

const WIDTH = 1600
const HEIGHT = 900
const DX = WIDTH / 2
const DY = HEIGHT / 2
const FOCAL = 900
const CUBE_WIDTH = 100
const WALK_SPEED = 10
const CAMERA_SPEED = 0.002

type Cube struct {
	x, y, z float32
	w       float32
}

type Player struct {
	x, y, z float32
	tx, ty  float32
}

type World struct {
	p     *Player
	cubes []Cube
}

func (p Player) dist2(c Cube) float32 {
	px := float64(c.x - p.x)
	py := float64(c.y - p.y)
	pz := float64(c.z - p.z)
	return float32(px*px + py*py*pz*pz)
}

func (p Player) castPoint(v rl.Vector3) (rl.Vector2, bool) {
	px := float64(v.X - p.x)
	py := float64(v.Y - p.y)
	pz := float64(v.Z - p.z)

	// theta y
	r := math.Sqrt(float64(px*px + pz*pz))

	th := math.Atan2(pz, px) + float64(p.ty)
	z := math.Sin(th) * r
	x := math.Cos(th) * r

	// theta x
	r = math.Sqrt(float64(z*z + py*py))
	th = math.Atan2(py, z) + float64(p.tx)
	// fmt.Println("th", th
	y := math.Sin(th) * r
	z = math.Cos(th) * r

	if z < 0 {
		return rl.Vector2{}, false
	}

	// cast to screen
	return rl.NewVector2(DX+float32(x*FOCAL/z), DY-float32(y*FOCAL/z)), true
}

func NewWorld() *World {
	world := World{}
	size := 1
	for x := range size {
		for z := range size {
			world.cubes = append(world.cubes, Cube{x: float32((x - size/2) * CUBE_WIDTH), y: -200, z: float32((z-size/2)*CUBE_WIDTH - CUBE_WIDTH/2), w: 100})
		}
	}
	world.p = &Player{x: 0, y: 0, z: 0, tx: 0, ty: 0}
	return &world
}

func (w *World) render() {
	slices.SortFunc(w.cubes, func(a, b Cube) int {
		return -cmp.Compare(w.p.dist2(a), w.p.dist2(b))
	})
	for _, cube := range w.cubes {
		w.draw(cube)
	}
}

func Sign(v float32) float32 {
	if v < 0 {
		return -1
	}
	return 1
}

func sides(dx, dy, dz float32) [][]float32 {
	return [][]float32{
		{dx, 1, 1}, {dx, -1, 1}, {dx, -1, -1}, {dx, 1, -1},
		{1, dy, 1}, {-1, dy, 1}, {-1, dy, -1}, {1, dy, -1},
		{1, 1, dz}, {-1, 1, dz}, {-1, -1, dz}, {1, -1, dz},
	}
}

func (w *World) draw(c Cube) {
	dx := Sign(w.p.x - c.x)
	dy := Sign(w.p.y - c.y)
	dz := Sign(w.p.z - c.z)
	points := sides(dx, dy, dz)

	for i := range 3 {
		var vs []rl.Vector2
		// p, ok := w.p.castPoint(rl.NewVector3(c.x+dx*c.w/2, c.y, c.z))
		// if ok {
		// 	vs = append(vs, p)
		// }
		for j := range 4 {
			sx, sy, sz := points[i*4+j][0], points[i*4+j][1], points[i*4+j][2]
			p, ok := w.p.castPoint(rl.NewVector3(c.x+sx*c.w/2, c.y+sy*c.w/2, c.z+sz*c.w/2))
			if !ok {
				return
			}
			vs = append(vs, p)
		}
		if len(vs) == 4 {
			rl.DrawTriangleFan(vs, rl.SkyBlue)
			vs = append(vs, vs[0])
			rl.DrawLineStrip(vs, rl.LightGray)
		}
	}

	// var ok = true
	// var vs []rl.Vector2
	// for _, a := range []int{0, 1, 3, 2} {
	// 	s1 := float32((a/2)*2 - 1)
	// 	s2 := float32((a%2)*2 - 1)
	// 	p, ok := w.p.castPoint(rl.NewVector3(c.x+dx, c.y+s1*c.w/2, c.z+s2*c.w/2))
	// 	if !ok {
	// 		return
	// 	}
	// 	vs = append(vs, p)
	// }
	// if len(vs) == 4 {
	// 	rl.DrawTriangleFan(vs, rl.SkyBlue)
	// 	vs = append(vs, vs[0])
	// 	rl.DrawLineStrip(vs, rl.LightGray)
	// }

	// p1, ok := w.p.castPoint(rl.NewVector3(c.x-c.w/2, c.y-c.w/2, c.z-c.w/2))
	// if !ok {
	// 	return
	// }
	// p2, ok := w.p.castPoint(rl.NewVector3(c.x+c.w/2, c.y-c.w/2, c.z-c.w/2))
	// if !ok {
	// 	return
	// }
	// p3, ok := w.p.castPoint(rl.NewVector3(c.x+c.w/2, c.y-c.w/2, c.z+c.w/2))
	// if !ok {
	// 	return
	// }
	// p4, ok := w.p.castPoint(rl.NewVector3(c.x-c.w/2, c.y-c.w/2, c.z+c.w/2))
	// if !ok {
	// 	return
	// }

	// rl.DrawTriangleFan([]rl.Vector2{p1, p2, p3, p4}, rl.SkyBlue)
	// rl.DrawLineStrip([]rl.Vector2{p1, p2, p3, p4, p1}, rl.LightGray)
}

func (w *World) update() {
	mouseMove := rl.GetMouseDelta()
	if mouseMove.X != 0 {
		w.p.ty += mouseMove.X * CAMERA_SPEED
	}
	if mouseMove.Y != 0 {
		w.p.tx += mouseMove.Y * CAMERA_SPEED
		w.p.tx = max(-math.Pi/2, min(math.Pi/2, w.p.tx))

	}
	if rl.IsKeyDown(rl.KeySpace) {
		if rl.IsKeyDown(rl.KeyLeftShift) {
			w.p.y -= WALK_SPEED
		} else {
			w.p.y += WALK_SPEED
		}
	}

	if rl.IsKeyDown(rl.KeyA) {
		dz := math.Sin(float64(w.p.ty))
		dx := math.Cos(float64(w.p.ty))
		w.p.z += float32(dz) * WALK_SPEED
		w.p.x -= float32(dx) * WALK_SPEED
	}
	if rl.IsKeyDown(rl.KeyD) {
		dz := math.Sin(float64(w.p.ty))
		dx := math.Cos(float64(w.p.ty))
		w.p.z -= float32(dz) * WALK_SPEED
		w.p.x += float32(dx) * WALK_SPEED
	}
	if rl.IsKeyDown(rl.KeyW) {
		dz := math.Sin(float64(math.Pi/2 - w.p.ty))
		dx := math.Cos(float64(math.Pi/2 - w.p.ty))
		w.p.z += float32(dz) * WALK_SPEED
		w.p.x += float32(dx) * WALK_SPEED
	}
	if rl.IsKeyDown(rl.KeyS) {
		dz := math.Sin(float64(math.Pi/2 - w.p.ty))
		dx := math.Cos(float64(math.Pi/2 - w.p.ty))
		w.p.z -= float32(dz) * WALK_SPEED
		w.p.x -= float32(dx) * WALK_SPEED
	}
}

func main() {
	rl.SetConfigFlags(uint32(rl.FlagVsyncHint))
	rl.InitWindow(WIDTH, HEIGHT, "Vision")
	rl.DisableCursor()
	defer rl.CloseWindow()

	world := NewWorld()

	for !rl.WindowShouldClose() {
		currentFPS := rl.GetFPS()

		rl.BeginDrawing()
		rl.ClearBackground(rl.White)

		world.update()
		world.render()

		fpsText := fmt.Sprintf("FPS: %d", currentFPS)
		rl.DrawText(fpsText, 10, 10, 20, rl.Lime)
		rl.EndDrawing()
	}
}
