package yphy

import (
	"math"
	"sort"
	"sync"
	"unsafe"
	"yam/y3d"
	"yam/ywd"
)

type Contact struct {
	World                   *ywd.World
	Normal                  y3d.Vec3 // A <- B
	Position                y3d.Vec3
	CoefficentOfRestitution float32
	Friction                float32
	Penetration             float32
	Basis                   y3d.Mat3
	A, B                    ywd.EntityId
}

func (p *Contact) SetContactNormal(a, b ywd.EntityId) {
	posA := p.World.GetComponent(a, ywd.PositionComponent).(y3d.Vec3)
	posb := p.World.GetComponent(b, ywd.PositionComponent).(y3d.Vec3)
	p.Normal = y3d.Normalize(y3d.Sub(posA, posb))
}

func (p *Contact) resolve(dt float32) {
	p.resolveInterpenetration()
	p.resolveVelocity(dt)
}

func (p *Contact) calculateSeperatingVelocity() float32 {
	avel := p.World.GetComponent(p.A, ywd.VelocityComponent).(y3d.Vec3)
	if p.B != ywd.NullEntity {
		bvel := p.World.GetComponent(p.B,
			ywd.VelocityComponent).(y3d.Vec3)
		avel = y3d.Sub(avel, bvel)
	}
	return y3d.Dot(avel, p.Normal)
}

func (p *Contact) ResolveRigidVelocity(dt float32) {
	w := p.World
	aRelPos := p.GetRelativePoint(p.World, CONTACT_A)
	aValues := w.Gather(p.A, ywd.InverseMassComponent,
		ywd.VelocityComponent,
		ywd.AngularVelocityComponent,
		ywd.InertiaTensorComponent)
	if aValues == nil {
		return
	}
	aTensor := aValues[ywd.InertiaTensorComponent].(InertiaTensor)
	dVelWorld := y3d.Cross(aRelPos, p.Normal)       //torque per unit impulse
	dVelWorld = aTensor.InverseTransform(dVelWorld) //rotation per unit impulse
	dVelWorld = y3d.Cross(dVelWorld, aRelPos)       // velocity per unit impulse
	deltaVelocity := y3d.Dot(dVelWorld, p.Normal)   // in contact coordinate
	deltaVelocity += aValues[ywd.InverseMassComponent].(float32)
	closingVelocity := y3d.Cross(aValues[ywd.AngularVelocityComponent].(y3d.Vec3), aRelPos) //linear velocity due to rotation
	closingVelocity = y3d.Add(closingVelocity, aValues[ywd.VelocityComponent].(y3d.Vec3))   //add normal linear velocity

	if p.B != ywd.NullEntity {
		bRelPos := p.GetRelativePoint(p.World, CONTACT_B)
		bValues := w.Gather(p.B, ywd.InverseMassComponent,
			ywd.VelocityComponent,
			ywd.AngularVelocityComponent,
			ywd.InertiaTensorComponent)
		if bValues == nil {
			return
		}
		bTensor := bValues[ywd.InertiaTensorComponent].(InertiaTensor)
		dVelWorld := y3d.Cross(bRelPos, p.Normal)       //torque per unit impulse
		dVelWorld = bTensor.InverseTransform(dVelWorld) //rotion per unit impulse
		dVelWorld = y3d.Cross(dVelWorld, bRelPos)       //velocity per unit impulse
		deltaVelocity += y3d.Dot(dVelWorld, p.Normal)
		deltaVelocity += aValues[ywd.InverseMassComponent].(float32)

		bClosingVelocity := y3d.Cross(bValues[ywd.AngularVelocityComponent].(y3d.Vec3), bRelPos) //linear velocity due to rotation
		closingVelocity = y3d.Add(closingVelocity, bClosingVelocity,
			bValues[ywd.VelocityComponent].(y3d.Vec3)) //add normal linear velocity
	}
	contactVelocity := p.Basis.TransformTranspose(closingVelocity) //move to contact coordinate
	// vs = -cvs => dvs = -vs - cvs = -(1+c)vs where the restitution is c
	desiredVelocity := -contactVelocity.X * (1 + p.CoefficentOfRestitution)
	impulseContact := y3d.Vec3{ //impulse per unit velocity change
		X: desiredVelocity / deltaVelocity,
	}
	impulse := p.Basis.MulVec3(impulseContact)
	velocityChange := y3d.Smul(impulse, aValues[ywd.InverseMassComponent].(float32))
	impulsiveTorque := y3d.Cross(impulse, aRelPos)
	rotationChange := aTensor.InverseTransform(impulsiveTorque)
	velocity := y3d.Add(aValues[ywd.VelocityComponent].(y3d.Vec3), velocityChange)
	rotation := y3d.Add(aValues[ywd.AngularVelocityComponent].(y3d.Vec3), rotationChange)
	w.SetComponent(p.A, ywd.VelocityComponent, velocity)
	w.SetComponent(p.A, ywd.AngularVelocityComponent, rotation)
	if p.B != ywd.NullEntity {
		bRelPos := p.GetRelativePoint(p.World, CONTACT_B)
		bValues := w.Gather(p.B, ywd.InverseMassComponent,
			ywd.VelocityComponent,
			ywd.AngularVelocityComponent,
			ywd.InertiaTensorComponent)
		if bValues == nil {
			return
		}
		impulse = y3d.Smul(impulse, -1)
		bTensor := bValues[ywd.InertiaTensorComponent].(InertiaTensor)
		velocityChange := y3d.Smul(impulse, bValues[ywd.InverseMassComponent].(float32))
		impulsiveTorque := y3d.Cross(impulse, bRelPos)
		rotationChange := bTensor.InverseTransform(impulsiveTorque)
		velocity := y3d.Add(bValues[ywd.VelocityComponent].(y3d.Vec3), velocityChange)
		rotation := y3d.Add(bValues[ywd.AngularVelocityComponent].(y3d.Vec3), rotationChange)
		w.SetComponent(p.B, ywd.VelocityComponent, velocity)
		w.SetComponent(p.B, ywd.AngularVelocityComponent, rotation)
	}
}

func (p *Contact) ResolveRigidInterpenetration(dt float32) {

}

func (p *Contact) resolveVelocity(dt float32) {
	sv := p.calculateSeperatingVelocity()
	if sv > 0 {
		//stationary or seperating
		return
	}
	nsv := -sv * p.CoefficentOfRestitution
	accCausedVelocity := p.World.GetComponent(p.A, ywd.AccelerationComponent).(y3d.Vec3)
	if p.B != ywd.NullEntity {
		accCausedVelocity = y3d.Sub(accCausedVelocity,
			p.World.GetComponent(p.B, ywd.AccelerationComponent).(y3d.Vec3))
	}
	accCausedSepVelocity := y3d.Dot(accCausedVelocity, p.Normal) * dt
	if accCausedSepVelocity < 0 {
		//we have closing velocity due to acceleration build up
		nsv += p.CoefficentOfRestitution * accCausedSepVelocity
		if nsv < 0 {
			nsv = 0
		}
	}
	dv := nsv - sv
	totalInverseMass := p.World.GetComponent(p.A, ywd.InverseMassComponent).(float32)
	if p.B != ywd.NullEntity {
		totalInverseMass += p.World.GetComponent(p.B, ywd.InverseMassComponent).(float32)
	}
	if totalInverseMass <= 0 {
		return
	}
	impluse := dv / totalInverseMass
	implusePerInverseMass := y3d.Smul(p.Normal, impluse)
	velocityA := p.World.GetComponent(p.A, ywd.VelocityComponent).(y3d.Vec3)
	inverseMassA := p.World.GetComponent(p.A, ywd.InverseMassComponent).(float32)

	velocityA = y3d.Add(velocityA, y3d.Smul(implusePerInverseMass, inverseMassA))
	p.World.SetComponent(p.A, ywd.VelocityComponent, velocityA)
	if p.B != ywd.NullEntity {
		velocity := p.World.GetComponent(p.B, ywd.VelocityComponent).(y3d.Vec3)
		inverseMass := p.World.GetComponent(p.B, ywd.InverseMassComponent).(float32)
		velocity = y3d.Add(velocity, y3d.Smul(implusePerInverseMass, -inverseMass))
		p.World.SetComponent(p.B, ywd.VelocityComponent, velocity)
	}
}

func (p *Contact) resolveInterpenetration() {
	if p.Penetration <= 0 {
		return
	}
	totalInverseMass := p.World.GetComponent(p.A, ywd.InverseMassComponent).(float32)
	if p.B != ywd.NullEntity {
		totalInverseMass += p.World.GetComponent(p.B, ywd.InverseMassComponent).(float32)
	}
	if totalInverseMass <= 0 {
		return //both particles have infinate mass
	}
	movePerIMass := y3d.Smul(p.Normal, (p.Penetration / totalInverseMass))
	movement := y3d.Smul(movePerIMass, p.World.GetComponent(p.A, ywd.InverseMassComponent).(float32))
	posA := y3d.Add(p.World.GetComponent(p.A, ywd.PositionComponent).(y3d.Vec3), movement)
	p.World.SetComponent(p.A, ywd.PositionComponent, posA)
	if p.B != ywd.NullEntity {
		movement := y3d.Smul(movePerIMass, -p.World.GetComponent(p.B, ywd.InverseMassComponent).(float32))
		posb := y3d.Add(p.World.GetComponent(p.B, ywd.PositionComponent).(y3d.Vec3), movement)
		p.World.SetComponent(p.B, ywd.PositionComponent, posb)
	}
}
func (p *Contact) GetRelativePoint(w *ywd.World, c ContactT) y3d.Vec3 {
	var e ywd.EntityId
	switch c {
	case CONTACT_A:
		e = p.A
	case CONTACT_B:
		e = p.B
	}
	position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
	return y3d.Sub(p.Position, position)
}

func (p *Contact) CalcBasis() {
	m := y3d.Mat3{}
	mv := unsafe.Slice((*y3d.Vec3)(unsafe.Pointer(&m)), 3)
	mv[0] = p.Normal
	if y3d.Abs(p.Normal.X) > y3d.Abs(p.Normal.Y) {
		//s := y3d.FastInvSqrt(p.Normal.X*p.Normal.X + p.Normal.Z*p.Normal.Z)
		s := float32(math.Sqrt(float64(p.Normal.X*p.Normal.X + p.Normal.Z*p.Normal.Z)))
		mv[1].X = p.Normal.Z * s
		mv[1].Y = 0
		mv[1].Z = -p.Normal.X * s

		mv[2].X = p.Normal.Y * mv[1].X
		mv[2].Y = p.Normal.Z*mv[1].X - p.Normal.X*mv[1].Z
		mv[2].Z = -p.Normal.Y * mv[1].X
	} else {
		s := float32(math.Sqrt(float64(p.Normal.Y*p.Normal.Y + p.Normal.Z*p.Normal.Z)))
		mv[1].X = 0
		mv[1].Y = -p.Normal.Z * s
		mv[1].Z = p.Normal.Y * s

		mv[2].X = p.Normal.Y*mv[1].Z - p.Normal.Z*mv[1].Y
		mv[2].Y = -p.Normal.X * mv[1].Z
		mv[2].Z = p.Normal.X * mv[1].Z
	}
	p.Basis = m
}

type ContactQueue struct {
	World       *ywd.World
	Friction    float32
	Restitution float32
	contacts    []Contact
	mu          sync.Mutex
}

func NewContactQueue(w *ywd.World) *ContactQueue {
	return &ContactQueue{
		World:    w,
		contacts: make([]Contact, 0),
	}
}

func (cq *ContactQueue) PushBack(contact Contact) {
	cq.mu.Lock()
	defer cq.mu.Unlock()
	contact.CalcBasis()
	cq.contacts = append(cq.contacts, contact)
}

func (cq *ContactQueue) sort() {
	sort.Slice(cq.contacts, func(i, j int) bool {
		a := cq.contacts[i]
		b := cq.contacts[j]
		//most negative first
		return a.calculateSeperatingVelocity() <
			b.calculateSeperatingVelocity()
	})
}

func (cq *ContactQueue) ResolveContacts(dt float32) {
	cq.mu.Lock()
	defer cq.mu.Unlock()

	iterations := len(cq.contacts) * 2
	for range iterations {
		cq.sort()
		contact := cq.contacts[0]
		if contact.calculateSeperatingVelocity() > 0 {
			break //if the first contact is seperating we are done
		}
		contact.resolve(dt)
	}
	cq.contacts = cq.contacts[:0]
}
