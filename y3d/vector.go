package y3d

import (
	"fmt"
	"math"
)

var (
	UNIT_X = Vec3{X: 1.0, Y: 0.0, Z: 0.0}
	UNIT_Y = Vec3{X: 0.0, Y: 1.0, Z: 0.0}
	UNIT_Z = Vec3{X: 0.0, Y: 0.0, Z: 1.0}
	ZEROV3 = Vec3{}
	UnitV3 = Vec3{X: 1, Y: 1, Z: 1}
)

type Vec2 struct {
	X, Y float32
}

type Vec3 struct {
	X, Y, Z float32
	//pad     float32
}

type Vec4 struct{ X, Y, Z, W float32 }

type IVec3 struct {
	X, Y, Z int
	//pad     int
}

func Add(v ...Vec3) Vec3 {
	lhs := Vec3{}
	for _, rhs := range v {
		lhs = Vec3{
			X: lhs.X + rhs.X,
			Y: lhs.Y + rhs.Y,
			Z: lhs.Z + rhs.Z,
		}
	}
	return lhs
}
func AddV4(v ...Vec4) Vec4 {
	lhs := Vec4{}
	for _, rhs := range v {
		lhs = Vec4{
			X: lhs.X + rhs.X,
			Y: lhs.Y + rhs.Y,
			Z: lhs.Z + rhs.Z,
			W: lhs.W + rhs.W,
		}
	}
	return lhs
}

func (v Vec3) AddScale(a Vec3, s float32) Vec3 {
	return Vec3{
		X: v.X + a.X*s,
		Y: v.Y + a.Y*s,
		Z: v.Z + a.Z*s,
	}
}

func Max(v ...Vec3) Vec3 {
	lhs := Vec3{
		X: -999999.99,
		Y: -999999.99,
		Z: -999999.99,
	}
	for _, rhs := range v {
		lhs = Vec3{
			X: max(lhs.X, rhs.X),
			Y: max(lhs.Y, rhs.Y),
			Z: max(lhs.Z, rhs.Z),
		}
	}
	return lhs
}

func Min(v ...Vec3) Vec3 {
	lhs := Vec3{
		X: 9999999.99,
		Y: 9999999.99,
		Z: 9999999.99,
	}
	for _, rhs := range v {
		lhs = Vec3{
			X: min(lhs.X, rhs.X),
			Y: min(lhs.Y, rhs.Y),
			Z: min(lhs.Z, rhs.Z),
		}
	}
	return lhs
}

func (v Vec3) Equal(q Vec3) bool {
	return v.X == q.X && v.Y == q.Y && v.Z == q.Z
}

func Sub(lhs, rhs Vec3) Vec3 {
	return Vec3{
		X: lhs.X - rhs.X,
		Y: lhs.Y - rhs.Y,
		Z: lhs.Z - rhs.Z,
	}
}
func SubV4(lhs, rhs Vec4) Vec4 {
	return Vec4{
		X: lhs.X - rhs.X,
		Y: lhs.Y - rhs.Y,
		Z: lhs.Z - rhs.Z,
		W: lhs.W - rhs.W,
	}
}

func Smul(v Vec3, s float32) Vec3 {
	return Vec3{
		X: v.X * s,
		Y: v.Y * s,
		Z: v.Z * s,
	}
}

func NegateVec3(v Vec3) Vec3 {
	return Vec3{
		X: -v.X,
		Y: -v.Y,
		Z: -v.Z,
	}
}

func Mul(lhs, rhs Vec3) Vec3 {
	return Vec3{
		X: lhs.X * rhs.X,
		Y: lhs.Y * rhs.Y,
		Z: lhs.Z * rhs.Z,
	}
}

func (v Vec3) Length() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
}

func (v Vec4) Length() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z + v.W*v.W)))
}

func (v Vec3) LengthSq() float32 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}
func (v Vec4) LengthSq() float32 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z + v.W*v.W
}

func Normalize(v Vec3) Vec3 {
	m := v.Length()
	if m > 0 {
		l := 1 / m
		return Vec3{
			X: v.X * l,
			Y: v.Y * l,
			Z: v.Z * l,
		}
	}
	return Vec3{}
}

func Distance(v1, v2 Vec3) float32 {
	dx := v1.X - v2.X
	dy := v1.Y - v2.Y
	dz := v1.Z - v2.Z
	return float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
}

func DistanceSqured(v1, v2 Vec3) float32 {
	dx := v1.X - v2.X
	dy := v1.Y - v2.Y
	dz := v1.Z - v2.Z
	return dx*dx + dy*dy + dz*dz
}

func GetForward2D(rad float64) Vec3 {
	x := float32(math.Cos(rad))
	y := float32(-math.Sin(rad)) //sdl +y is down
	return Vec3{
		X: x,
		Y: y,
		Z: 0,
	}
}

func GetAngle2D(v Vec3) float64 {
	return math.Atan2(float64(-v.Y), float64(v.X))
}

func Dot(v, q Vec3) float32 {
	return v.X*q.X + v.Y*q.Y + v.Z*q.Z
}

func DotV4(v, q Vec4) float32 {
	return v.X*q.X + v.Y*q.Y + v.Z*q.Z + v.W*q.W
}

func Cross(v, q Vec3) Vec3 {
	x := v.Y*q.Z - v.Z*q.Y
	y := v.Z*q.X - v.X*q.Z
	z := v.X*q.Y - v.Y*q.X
	return Vec3{
		X: x,
		Y: y,
		Z: z,
	}
}

func Lerp(a, b Vec3, t float32) Vec3 {
	t1 := 1 - t
	return Vec3{
		X: a.X*t1 + b.X*t,
		Y: a.Y*t1 + b.Y*t,
		Z: a.Z*t1 + b.Z*t,
	}
}

func Berp(a, b, c Vec3, t float32) Vec3 {
	i1 := Lerp(a, b, t)
	i2 := Lerp(b, c, t)
	return Lerp(i1, i2, t)
}

// assumes N is normalised
func ReflectVec3(I Vec3, N Vec3) Vec3 {
	r := Sub(I, Smul(N, 2*Dot(I, N)))
	return r
}

func (v Vec3) String() string {
	return fmt.Sprintf("[X:%.2f Y:%.2f Z:%.2f]\n", v.X, v.Y, v.Z)
}

func SDiv(v Vec3, s float32) Vec3 {
	if math.Abs(float64(s)) < NearZero {
		panic("divide by zero")
	}
	return Vec3{
		X: v.X / s,
		Y: v.Y / s,
		Z: v.Z / s,
	}
}

func InvertVec3(v Vec3) Vec3 {
	return Vec3{
		X: 1 / v.X,
		Y: 1 / v.Y,
		Z: 1 / v.Z,
	}
}
