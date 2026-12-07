package yphy

import (
	"math"
	"unsafe"
	"yam/y3d"
	"yam/ywd"
)

func GenerateContactBoxSphere(cq *ContactQueue, t Box, s Sphere) {
	scenter := s.World.C
	closestPoint := t.World.ClosestPoint(scenter)
	dist := y3d.Sub(closestPoint, scenter).LengthSq()
	if dist > s.World.R*s.World.R {
		return
	}
	contact := Contact{
		World:                   cq.World,
		Position:                closestPoint,
		Normal:                  y3d.Normalize(y3d.Sub(closestPoint, scenter)),
		Penetration:             s.World.R - y3d.Distance(closestPoint, scenter),
		A:                       t.Body,
		B:                       s.Body,
		CoefficentOfRestitution: cq.Restitution,
		Friction:                cq.Friction,
	}
	cq.PushBack(contact)
}

func GenerateContactOrientedBoxSphere(cq *ContactQueue, t OrientedBox, s Sphere) {
	scenter := s.World.C
	closestPoint := t.World.ClosestPoint(scenter)
	dist := y3d.Sub(closestPoint, scenter).LengthSq()
	if dist > s.World.R*s.World.R {
		return
	}
	contact := Contact{
		World:                   cq.World,
		Position:                closestPoint,
		Normal:                  y3d.Normalize(y3d.Sub(closestPoint, scenter)),
		Penetration:             s.World.R - y3d.Distance(closestPoint, scenter),
		A:                       s.Body,
		B:                       t.Body,
		CoefficentOfRestitution: cq.Restitution,
		Friction:                cq.Friction,
	}
	cq.PushBack(contact)
}

func GenerateContactPlaneSphere(cq *ContactQueue, t Plane, s Sphere) {
	dist := t.World.SignedDistance(s.World.C) - s.World.R
	if dist > 0 {
		return
	}
	contact := Contact{
		World:                   cq.World,
		Position:                y3d.Sub(s.World.C, y3d.Smul(t.World.N, s.World.R)),
		Normal:                  t.World.N,
		Penetration:             -dist,
		A:                       s.Body,
		B:                       ywd.NullEntity, //plane is null
		CoefficentOfRestitution: cq.Restitution,
		Friction:                cq.Friction,
	}
	cq.PushBack(contact)
}

func GenerateContactSphereSphere(cq *ContactQueue, t Sphere, s Sphere) {
	closestPoint := t.World.C
	dist := y3d.Sub(closestPoint, s.World.C).LengthSq()
	if dist > (s.World.R+t.World.R)*(s.World.R+t.World.R) {
		return
	}
	contact := Contact{
		World:                   cq.World,
		Position:                y3d.Add(s.World.C, y3d.Smul(y3d.Sub(closestPoint, s.World.C), 0.5)),
		Normal:                  y3d.Normalize(y3d.Sub(closestPoint, s.World.C)),
		Penetration:             (s.World.R + t.World.R) - y3d.Distance(closestPoint, s.World.C),
		A:                       t.Body,
		B:                       s.Body,
		CoefficentOfRestitution: cq.Restitution,
		Friction:                cq.Friction,
	}
	cq.PushBack(contact)
}

func GenerateContactOrientedBoxOrientedBox(cq *ContactQueue, t OrientedBox, s OrientedBox) {
	tc := t.World.Center
	sc := s.World.Center
	d := y3d.Sub(tc, sc)
	overlap := float32(0)
	bestOverlap := float32(math.MaxFloat32)
	best := 0xffffff
	axis := t.World.Axes[0]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 0
		}
	}
	axis = t.World.Axes[1]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 1
		}
	}
	axis = t.World.Axes[2]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 2
		}
	}
	axis = s.World.Axes[0]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 3
		}
	}
	axis = s.World.Axes[1]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 4
		}
	}
	axis = s.World.Axes[2]
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 5
		}
	}
	bestSingleAxis := best
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[0], s.World.Axes[0]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 6
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[0], s.World.Axes[1]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 7
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[0], s.World.Axes[2]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 8
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[1], s.World.Axes[0]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 9
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[1], s.World.Axes[1]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 10
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[1], s.World.Axes[2]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 11
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[2], s.World.Axes[0]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 12
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[2], s.World.Axes[1]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 13
		}
	}
	axis = y3d.Normalize(y3d.Cross(t.World.Axes[2], s.World.Axes[2]))
	if axis.LengthSq() > y3d.NearZero {
		projA := t.World.Project(axis)
		projB := s.World.Project(axis)
		projT := y3d.Abs(y3d.Dot(d, axis))
		overlap = projA + projB - projT
		if overlap <= 0 {
			return
		}
		if overlap < bestOverlap {
			bestOverlap = overlap
			best = 14
		}
	}
	if best < 3 {
		normal := t.World.Axes[best]
		if y3d.Dot(d, normal) < 0 {
			normal = y3d.Smul(normal, -1)
		}
		vertex := s.World.Extents
		if y3d.Dot(s.World.Axes[0], normal) < 0 {
			vertex.X = -vertex.X
		}
		if y3d.Dot(s.World.Axes[1], normal) < 0 {
			vertex.Y = -vertex.Y
		}
		if y3d.Dot(s.World.Axes[2], normal) < 0 {
			vertex.Z = -vertex.Z
		}
		contact := Contact{
			Position:                y3d.Add(sc, vertex),
			Normal:                  normal,
			Penetration:             bestOverlap,
			A:                       t.Body,
			B:                       s.Body,
			CoefficentOfRestitution: cq.Restitution,
			Friction:                cq.Friction,
		}
		cq.PushBack(contact)
	} else if best < 6 {
		normal := s.World.Axes[best-3]
		sd := y3d.Smul(d, -1.0)
		if y3d.Dot(sd, normal) < 0 {
			normal = y3d.Smul(normal, -1)
		}
		vertex := t.World.Extents
		if y3d.Dot(t.World.Axes[0], normal) < 0 {
			vertex.X = -vertex.X
		}
		if y3d.Dot(t.World.Axes[1], normal) < 0 {
			vertex.Y = -vertex.Y
		}
		if y3d.Dot(t.World.Axes[2], normal) < 0 {
			vertex.Z = -vertex.Z
		}
		vertex = t.World.GetTransform().MulVec3W(vertex)
		contact := Contact{
			World:                   cq.World,
			Position:                vertex,
			Normal:                  normal,
			Penetration:             bestOverlap,
			A:                       t.Body,
			B:                       s.Body,
			CoefficentOfRestitution: cq.Restitution,
			Friction:                cq.Friction,
		}
		cq.PushBack(contact)
		return
	} else {
		best -= 6
		tAxisIndex := best / 3
		sAxisIndex := best % 3
		tAxis := t.World.Axes[tAxisIndex]
		sAxis := s.World.Axes[sAxisIndex]

		normal := y3d.Normalize(y3d.Cross(tAxis, sAxis))
		if y3d.Dot(d, normal) < 0 {
			normal = y3d.Smul(normal, -1)
		}
		ptOnEdgeT := t.World.Extents
		ptOnEdgeS := s.World.Extents
		vPtOnEdgeT := unsafe.Slice((*float32)(unsafe.Pointer(&ptOnEdgeT)), 3)
		vPtOnEdgeS := unsafe.Slice((*float32)(unsafe.Pointer(&ptOnEdgeS)), 3)
		sizeT := vPtOnEdgeT[tAxisIndex]
		sizeS := vPtOnEdgeS[sAxisIndex]
		for i := range 3 {
			if i == tAxisIndex {
				vPtOnEdgeT[i] = 0
			} else if y3d.Dot(t.World.Axes[i], normal) > 0 {
				vPtOnEdgeT[i] = -vPtOnEdgeT[i]
			}
			if i == sAxisIndex {
				vPtOnEdgeS[i] = 0
			} else if y3d.Dot(s.World.Axes[i], normal) < 0 {
				vPtOnEdgeS[i] = -vPtOnEdgeS[i]
			}
		}
		ptOnEdgeT = t.World.GetTransform().MulVec3W(ptOnEdgeT)
		ptOnEdgeS = s.World.GetTransform().MulVec3W(ptOnEdgeS)
		vertex := contactPoint(ptOnEdgeT, tAxis, ptOnEdgeS,
			sAxis, sizeT, sizeS, (bestSingleAxis > 2))
		contact := Contact{
			World:                   cq.World,
			Position:                vertex,
			Normal:                  normal,
			Penetration:             bestOverlap,
			CoefficentOfRestitution: cq.Restitution,
			Friction:                cq.Friction,
			A:                       t.Body,
			B:                       s.Body,
		}
		cq.PushBack(contact)
	}

}

func contactPoint(p1, d1, p2, d2 y3d.Vec3, s1, s2 float32, useA bool) y3d.Vec3 {
	dp := y3d.Sub(p1, p2)
	smOne := d1.LengthSq()
	smTwo := d2.LengthSq()
	d1d2 := y3d.Dot(d1, d2)
	dpStaOne := y3d.Dot(d1, dp)
	dpStaTwo := y3d.Dot(d2, dp)
	denom := smOne*smTwo - d1d2*d1d2

	if y3d.Abs(denom) < y3d.NearZero {
		if useA {
			return p1
		} else {
			return p2
		}
	}
	mua := (d1d2*dpStaTwo - smTwo*dpStaOne) / denom
	mub := (smOne*dpStaTwo - d1d2*dpStaOne) / denom
	if mua > s1 ||
		mua < -s1 ||
		mub > s2 ||
		mub < -s2 {
		if useA {
			return p1
		} else {
			return p2
		}
	} else {
		cOne := p1.AddScale(d1, mua)
		cTwo := p2.AddScale(d2, mub)
		return y3d.Add(y3d.Smul(cOne, 0.5),
			y3d.Smul(cTwo, 0.5))
	}
}

func GenerateContactBoxPlane(cq *ContactQueue, t Box, s Plane) {
	vertices := t.World.GetVertices()
	for _, vertex := range vertices {
		dist := s.World.SignedDistance(vertex)
		if dist < 0 {
			contact := Contact{
				World:                   cq.World,
				Position:                y3d.Sub(vertex, y3d.Smul(s.World.N, -dist)),
				Normal:                  s.World.N,
				Penetration:             -dist,
				A:                       t.Body,
				B:                       ywd.NullEntity, //plane should be null, assume immoveable
				CoefficentOfRestitution: cq.Restitution,
				Friction:                cq.Friction,
			}
			cq.PushBack(contact)
		}
	}
}

func GenerateContactOrientedBoxPlane(cq *ContactQueue, t OrientedBox, s Plane) {
	vertices := t.World.GetVertices()
	for _, vertex := range vertices {
		dist := s.World.SignedDistance(vertex)
		if dist < 0 {
			contact := Contact{
				World:                   cq.World,
				Position:                y3d.Sub(vertex, y3d.Smul(s.World.N, -dist)),
				Normal:                  s.World.N,
				Penetration:             -dist,
				A:                       t.Body,
				B:                       ywd.NullEntity,
				CoefficentOfRestitution: cq.Restitution,
				Friction:                cq.Friction,
			}
			cq.PushBack(contact)
		}
	}
}
