package y3d

import (
	"math"
)

type Sphere struct {
	C Vec3
	R float32
}

func SphereIntersects(a, b Sphere) bool {
	d := DistanceSqured(b.C, a.C)
	return d <= (a.R+b.R)*(a.R+b.R)
}

func (s Sphere) Contains(point Vec3) bool {
	distsq := DistanceSqured(s.C, point)
	return distsq <= (s.R * s.R)
}
func (s Sphere) WhichSide(p Plane) Side {
	d := p.SignedDistance(s.C)
	switch {
	case d > s.R:
		return FRONT
	case d < -s.R:
		return BACK
	}
	return PLANER
}

// finds, if possible the exact point in which two spheres intersects between 2 frames
func SweptSphere(p0, p1, q0, q1 Sphere) (float32, bool) {
	X := Sub(p0.C, q0.C)
	Y := Sub(Sub(p1.C, p0.C), Sub(q1.C, q0.C))
	a := Dot(Y, Y)
	b := 2 * Dot(X, Y)
	sumRadaii := p0.R + q0.R
	c := Dot(X, X) - (sumRadaii * sumRadaii)
	disc := b*b - 4.0*a*c
	if disc < 0 {
		return 0, false
	}
	disc = float32(math.Sqrt(float64(disc)))
	outT := -(b - disc) / 2 * a
	return outT, (outT >= 0 && outT < 1)
}

func (s *Sphere) Grow(a, b Sphere) {
	distsq := DistanceSqured(b.C, a.C)
	radiusDiff := b.R - a.R
	centerOffset := Sub(b.C, a.C)
	if radiusDiff*radiusDiff >= distsq {
		if a.R > b.R {
			s.C = a.C
			s.R = a.R
		} else {
			s.C = b.C
			s.R = b.R
		}
	} else {
		dist := float32(math.Sqrt(float64(distsq)))
		s.R = (dist + a.R + b.R) * 0.5
		s.C = a.C
		if dist > 0 {
			s.C.AddScale(centerOffset, ((s.R - a.R) / dist))
		}
	}
}

func (s Sphere) Growth(a Sphere) float32 {
	distsq := DistanceSqured(a.C, s.C)
	radiusDiff := a.R - s.R
	if radiusDiff*radiusDiff >= distsq {
		if s.R > a.R {
			return 0
		} else {
			return a.R - s.R
		}
	} else {
		dist := float32(math.Sqrt(float64(distsq)))
		return (dist + a.R + s.R) * 0.5
	}
}
