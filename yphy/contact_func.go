package yphy

import "yam/y3d"

func GenerateContactBoxSphere(cq *ContactQueue, t Box, s Sphere) {
	scenter := s.World.C
	closestPoint := t.World.ClosestPoint(scenter)
	dist := y3d.Sub(closestPoint, scenter).LengthSq()
	if dist > s.World.R*s.World.R {
		return
	}
	contact := Contact{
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

func GenerateContactOrientedBoxSphere(cq *ContactQueue, t OrientedBox, s Sphere) {
	scenter := s.World.C
	closestPoint := t.World.ClosestPoint(scenter)
	dist := y3d.Sub(closestPoint, scenter).LengthSq()
	if dist > s.World.R*s.World.R {
		return
	}
	contact := Contact{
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
		Position:                y3d.Sub(s.World.C, y3d.Smul(t.World.N, s.World.R)),
		Normal:                  t.World.N,
		Penetration:             -dist,
		A:                       s.Body,
		B:                       t.Body,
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
		Position:                y3d.Add(s.World.C, y3d.Smul(y3d.Sub(closestPoint, s.World.C), 0.5)),
		Normal:                  y3d.Normalize(y3d.Sub(closestPoint, s.World.C)),
		Penetration:             (s.World.R + t.World.R) - y3d.Distance(closestPoint, s.World.C),
		A:                       s.Body,
		B:                       t.Body,
		CoefficentOfRestitution: cq.Restitution,
		Friction:                cq.Friction,
	}
	cq.PushBack(contact)
}

func GenerateContactBoxBox(cq *ContactQueue, t Box, s Box) {
}

func GenerateContactOrientedBoxOrientedBox(cq *ContactQueue, t OrientedBox, s OrientedBox) {
}

func GenerateContactBoxOrientedBox(cq *ContactQueue, t Box, s OrientedBox) {
}

func GenerateContactBoxPlane(cq *ContactQueue, t Box, s Plane) {
	vertices := t.World.GetVertices()
	for _, vertex := range vertices {
		dist := s.World.SignedDistance(vertex)
		if dist < 0 {
			contact := Contact{
				Position:                vertex,
				Normal:                  s.World.N,
				Penetration:             -dist,
				A:                       t.Body,
				B:                       s.Body,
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
				Position:                vertex,
				Normal:                  s.World.N,
				Penetration:             -dist,
				A:                       t.Body,
				B:                       s.Body,
				CoefficentOfRestitution: cq.Restitution,
				Friction:                cq.Friction,
			}
			cq.PushBack(contact)
		}
	}
}
