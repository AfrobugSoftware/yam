package yphy

import (
	"math"
	"sort"
	"sync"
	"unsafe"
	"yam/y3d"
	"yam/ywd"
)

var (
	VelocityLimit       float32 = 0.15 //
	AngularLimitContant float32 = 0.2
	PositionIterations  int
	VelocityIterations  int
)

type Contact struct {
	World                   *ywd.World
	A, B                    ywd.EntityId
	Normal                  y3d.Vec3 // A <- B
	Position                y3d.Vec3
	CoefficentOfRestitution float32
	Friction                float32
	Penetration             float32
	DesiredVelovityChange   float32
	ContactVelocity         y3d.Vec3
	RelativePosition        [2]y3d.Vec3
	Basis                   y3d.Mat3
}

func (p *Contact) GetContactVelocity(c ContactT, dt float32) y3d.Vec3 {
	var e ywd.EntityId
	switch c {
	case CONTACT_A:
		e = p.A
	case CONTACT_B:
		e = p.B
	}
	if e == ywd.NullEntity {
		return y3d.ZEROV3
	}
	relPos := p.RelativePosition[c]
	velocity := p.World.GetComponent(e, ywd.VelocityComponent).(y3d.Vec3)
	rotation := y3d.Cross(p.World.GetComponent(e, ywd.AngularVelocityComponent).(y3d.Vec3), relPos)
	closingVelocity := y3d.Add(velocity, rotation)
	closingVelocity = p.Basis.TransformTranspose(closingVelocity)

	accleratedVelocity := y3d.Smul(p.World.GetComponent(e, ywd.LastFrameAccelerationComponent).(y3d.Vec3), dt)
	accleratedVelocity.X = 0
	accleratedVelocity = p.Basis.TransformTranspose(accleratedVelocity)

	return y3d.Add(closingVelocity, accleratedVelocity)
}

func (p *Contact) CalculateDesiredVelocityChange(dt float32) {
	scaledContact := y3d.Smul(p.Normal, dt)
	accleratedVelocity := y3d.Dot(p.World.GetComponent(p.A, ywd.LastFrameAccelerationComponent).(y3d.Vec3),
		scaledContact)
	if p.B != ywd.NullEntity {
		accleratedVelocity -= y3d.Dot(p.World.GetComponent(p.B, ywd.LastFrameAccelerationComponent).(y3d.Vec3),
			scaledContact)
	}

	thisResistution := p.CoefficentOfRestitution
	if y3d.Abs(p.ContactVelocity.X) < VelocityLimit {
		thisResistution = 0
	}
	p.DesiredVelovityChange = -p.ContactVelocity.X - thisResistution*(p.ContactVelocity.X-accleratedVelocity)
}

func (p *Contact) DoVelocityChange(ABody,
	BBody map[ywd.ComponentId]ywd.Component) (velocity, rotation [2]y3d.Vec3) {
	w := p.World
	//calculate impluse per velocity change
	var impulse y3d.Vec3
	ATensor := ABody[ywd.InertiaTensorComponent].(InertiaTensor)
	ATensorWorld := ATensor.GetInertialTensorWorld()
	if p.Friction == 0 {
		DeltaVelocity := y3d.Cross(p.RelativePosition[CONTACT_A], p.Normal)     //unit impulse
		DeltaVelocity = ATensorWorld.MulVec3(DeltaVelocity)                     //rotation/angular velocity change per unit impulse
		DeltaVelocity = y3d.Cross(DeltaVelocity, p.RelativePosition[CONTACT_A]) //linear velocity change per unit impulse caused by the rotation
		dv := y3d.Dot(DeltaVelocity, p.Normal) + ABody[ywd.InverseMassComponent].(float32)
		if BBody != nil {
			BTensor := BBody[ywd.InertiaTensorComponent].(InertiaTensor)
			BTensorWorld := BTensor.GetInertialTensorWorld()
			DeltaVelocity = y3d.Cross(p.RelativePosition[CONTACT_B], p.Normal)
			DeltaVelocity = BTensorWorld.MulVec3(DeltaVelocity)
			DeltaVelocity = y3d.Cross(DeltaVelocity, p.RelativePosition[CONTACT_B])
			dv += y3d.Dot(DeltaVelocity, p.Normal) + BBody[ywd.InverseMassComponent].(float32)
		}
		impulseContact := y3d.Vec3{ //impulse per unit velocity change
			X: p.DesiredVelovityChange / dv,
		}
		impulse = p.Basis.MulVec3(impulseContact)
	} else {
		inverseMass := ABody[ywd.InverseMassComponent].(float32)
		impulseToTorque := y3d.CreateSkewSymetricMat3(p.RelativePosition[CONTACT_A])
		deltaVelWorld := impulseToTorque
		deltaVelWorld = deltaVelWorld.Mul(ATensorWorld)
		deltaVelWorld = deltaVelWorld.Mul(impulseToTorque)
		deltaVelWorld.Scale(-1)
		if p.B != ywd.NullEntity {
			BTensor := BBody[ywd.InertiaTensorComponent].(InertiaTensor)
			BTensorWorld := BTensor.GetInertialTensorWorld()

			impulseToTorque = y3d.CreateSkewSymetricMat3(p.RelativePosition[CONTACT_B])
			deltaVelWorld2 := impulseToTorque
			deltaVelWorld2 = deltaVelWorld2.Mul(BTensorWorld)
			deltaVelWorld2 = deltaVelWorld2.Mul(impulseToTorque)
			deltaVelWorld2.Scale(-1)

			inverseMass += BBody[ywd.InverseMassComponent].(float32)
			deltaVelWorld = y3d.AddMat3(deltaVelWorld, deltaVelWorld2)
		}
		deltaVelocity := p.Basis.Transpose()
		deltaVelocity = deltaVelocity.Mul(deltaVelWorld)
		deltaVelocity = deltaVelocity.Mul(p.Basis)
		deltaVelocity[0] += inverseMass
		deltaVelocity[4] += inverseMass
		deltaVelocity[8] += inverseMass

		impulseMatrix := deltaVelocity.Inverse()
		velToKill := y3d.Vec3{
			X: p.DesiredVelovityChange,
			Y: -p.ContactVelocity.Y,
			Z: -p.ContactVelocity.Z,
		}
		impulseContact := impulseMatrix.MulVec3(velToKill)
		planerImpluse := float32(math.Sqrt(float64(impulseContact.Y*impulseContact.Y +
			impulseContact.Z*impulseContact.Z)))
		if planerImpluse > impulseContact.X*p.Friction {
			impulseContact.Y /= planerImpluse
			impulseContact.Z /= planerImpluse
			impulseContact.X = deltaVelocity[0] + deltaVelocity[3]*p.Friction*impulseContact.Y + deltaVelocity[6]*p.Friction*impulseContact.Z
			impulseContact.X = p.DesiredVelovityChange / impulseContact.X
			impulseContact.Y = p.Friction * impulseContact.X
			impulseContact.Z = p.Friction * impulseContact.X
		}
		impulse = p.Basis.MulVec3(impulseContact)
	}

	impulseTorque := y3d.Cross(p.RelativePosition[CONTACT_A], impulse) //get the torque
	rotation[CONTACT_A] = ATensorWorld.MulVec3(impulseTorque)
	velocity[CONTACT_A] = y3d.Smul(impulse, ABody[ywd.InverseMassComponent].(float32))

	w.SetComponent(p.A, ywd.VelocityComponent,
		y3d.Add(ABody[ywd.VelocityComponent].(y3d.Vec3), velocity[CONTACT_A]))
	w.SetComponent(p.A, ywd.AngularVelocityComponent,
		y3d.Add(ABody[ywd.AngularVelocityComponent].(y3d.Vec3), rotation[CONTACT_A]))
	if BBody != nil {
		impulse = y3d.Smul(impulse, -1)
		BTensor := BBody[ywd.InertiaTensorComponent].(InertiaTensor)
		BTensorWorld := BTensor.GetInertialTensorWorld()

		impulseTorque = y3d.Cross(p.RelativePosition[CONTACT_A], impulse)

		velocity[CONTACT_B] = y3d.Smul(impulse, BBody[ywd.InverseMassComponent].(float32))
		rotation[CONTACT_B] = BTensorWorld.MulVec3(impulseTorque)

		w.SetComponent(p.B, ywd.VelocityComponent,
			y3d.Add(BBody[ywd.VelocityComponent].(y3d.Vec3), velocity[CONTACT_B]))
		w.SetComponent(p.B, ywd.AngularVelocityComponent,
			y3d.Add(BBody[ywd.AngularVelocityComponent].(y3d.Vec3), rotation[CONTACT_B]))
	}
	return
}

func (p *Contact) DoPositionChange(ABody, BBody map[ywd.ComponentId]ywd.Component) (linearChange, angularChange [2]y3d.Vec3) {
	w := p.World
	var angularInertia, linearInertia, angularMove, linearMove [2]float32
	ATensor := ABody[ywd.InertiaTensorComponent].(InertiaTensor)
	ATensorWorld := ATensor.GetInertialTensorWorld()

	angularInertiaWorld := y3d.Cross(p.RelativePosition[CONTACT_A], p.Normal)
	angularInertiaWorld = ATensorWorld.MulVec3(angularInertiaWorld)
	angularInertiaWorld = y3d.Cross(angularInertiaWorld, p.RelativePosition[CONTACT_A])
	angularInertia[CONTACT_A] = y3d.Dot(angularInertiaWorld, p.Normal)

	linearInertia[CONTACT_A] = ABody[ywd.InverseMassComponent].(float32)
	totalInteria := angularInertia[CONTACT_A] + linearInertia[CONTACT_A]
	if BBody != nil {
		BTensor := BBody[ywd.InertiaTensorComponent].(InertiaTensor)
		BTensorWorld := BTensor.GetInertialTensorWorld()
		angularInertiaWorld := y3d.Cross(p.RelativePosition[CONTACT_B], p.Normal)
		angularInertiaWorld = BTensorWorld.MulVec3(angularInertiaWorld)
		angularInertiaWorld = y3d.Cross(angularInertiaWorld, p.RelativePosition[CONTACT_B])

		angularInertia[CONTACT_B] = y3d.Dot(angularInertiaWorld, p.Normal)
		linearInertia[CONTACT_B] = BBody[ywd.InverseMassComponent].(float32)
		totalInteria += angularInertia[CONTACT_B] + linearInertia[CONTACT_B]
	}
	inverseInertia := 1 / totalInteria
	linearMove[CONTACT_A] = p.Penetration * linearInertia[CONTACT_A] * inverseInertia
	angularMove[CONTACT_A] = p.Penetration * angularInertia[CONTACT_A] * inverseInertia
	projection := p.RelativePosition[CONTACT_A]
	projection = projection.AddScale(p.Normal, -y3d.Dot(p.RelativePosition[CONTACT_A], p.Normal)) // ? the lever arm
	maxMagnitude := AngularLimitContant * projection.Length()
	if angularMove[CONTACT_A] < -maxMagnitude {
		totalMove := linearMove[CONTACT_A] + angularMove[CONTACT_A]
		angularMove[CONTACT_A] = -maxMagnitude
		linearMove[CONTACT_A] = totalMove - angularMove[CONTACT_A]
	} else if angularMove[CONTACT_A] > maxMagnitude {
		totalMove := linearMove[CONTACT_A] + angularMove[CONTACT_A]
		angularMove[CONTACT_A] = maxMagnitude
		linearMove[CONTACT_A] = totalMove - angularMove[CONTACT_A]
	}

	if BBody != nil {
		linearMove[CONTACT_B] = -p.Penetration * linearInertia[CONTACT_B] * inverseInertia
		angularMove[CONTACT_B] = -p.Penetration * angularInertia[CONTACT_B] * inverseInertia
		projection := p.RelativePosition[CONTACT_B]
		projection = projection.AddScale(p.Normal,
			-y3d.Dot(p.RelativePosition[CONTACT_B], p.Normal)) // ?
		maxMagnitude := AngularLimitContant * projection.Length()
		if angularMove[CONTACT_B] < -maxMagnitude {
			totalMove := linearMove[CONTACT_B] + angularMove[CONTACT_B]
			angularMove[CONTACT_B] = -maxMagnitude
			linearMove[CONTACT_B] = totalMove - angularMove[CONTACT_B]
		} else if angularMove[CONTACT_B] > maxMagnitude {
			totalMove := linearMove[CONTACT_B] + angularMove[CONTACT_B]
			angularMove[CONTACT_B] = maxMagnitude
			linearMove[CONTACT_B] = totalMove - angularMove[CONTACT_B]
		}
	}
	linearChange[CONTACT_A] = y3d.Smul(p.Normal, linearMove[CONTACT_A])
	w.SetComponent(p.A, ywd.PositionComponent, y3d.Add(ABody[ywd.PositionComponent].(y3d.Vec3),
		linearChange[CONTACT_A]))
	if angularMove[CONTACT_A] != 0 {
		impulsiveTorque := y3d.Cross(p.RelativePosition[CONTACT_A], p.Normal)
		impulsePerMove := ATensorWorld.MulVec3(impulsiveTorque)
		angularChange[CONTACT_A] = y3d.Smul(impulsePerMove, angularMove[CONTACT_A]/angularInertia[CONTACT_A])
	}
	orientation := ABody[ywd.OrientationComponent].(y3d.Quaternion)
	orientation = orientation.AddScale(angularChange[CONTACT_A], 1.0)
	orientation = orientation.Unit()
	w.SetComponent(p.A, ywd.OrientationComponent, orientation)

	if BBody != nil {
		BTensor := BBody[ywd.InertiaTensorComponent].(InertiaTensor)
		BTensorWorld := BTensor.GetInertialTensorWorld()
		linearChange[CONTACT_B] = y3d.Smul(p.Normal, linearMove[CONTACT_B])
		w.SetComponent(p.B, ywd.PositionComponent,
			y3d.Add(BBody[ywd.PositionComponent].(y3d.Vec3), linearChange[CONTACT_B]))
		if angularMove[CONTACT_B] != 0 {
			impulsiveTorque := y3d.Cross(p.RelativePosition[CONTACT_B], p.Normal) // shouldnt this normal be in the opposite direction ?
			impulsePerMove := BTensorWorld.MulVec3(impulsiveTorque)
			angularChange[CONTACT_B] = y3d.Smul(impulsePerMove, angularMove[CONTACT_B]/angularInertia[CONTACT_B])
		}
		orientation := ABody[ywd.OrientationComponent].(y3d.Quaternion)
		orientation = orientation.AddScale(angularChange[CONTACT_B], 1.0)
		orientation = orientation.Unit()
		w.SetComponent(p.A, ywd.OrientationComponent, orientation)
	}
	return
}

func (p *Contact) CalculateInternals(dt float32) {
	p.CalcBasis()
	p.RelativePosition[CONTACT_A] = p.GetRelativePoint(CONTACT_A)
	p.RelativePosition[CONTACT_B] = p.GetRelativePoint(CONTACT_B)
	p.ContactVelocity = p.GetContactVelocity(CONTACT_A, dt)
	if p.B != ywd.NullEntity {
		p.ContactVelocity = y3d.Sub(p.ContactVelocity, p.GetContactVelocity(CONTACT_B, dt))
	}
	p.CalculateDesiredVelocityChange(dt)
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
func (p *Contact) GetRelativePoint(c ContactT) y3d.Vec3 {
	var e ywd.EntityId
	switch c {
	case CONTACT_A:
		e = p.A
	case CONTACT_B:
		e = p.B
	}
	if e == ywd.NullEntity {
		return y3d.ZEROV3
	}
	position := p.World.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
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
		World:       w,
		contacts:    make([]Contact, 0),
		Restitution: 0.5,
		Friction:    0.05,
	}
}

func (cq *ContactQueue) PrepareContacts(dt float32) {
	for i := range cq.contacts {
		cq.contacts[i].CalculateInternals(dt)
	}
}

func (cq *ContactQueue) AdjustPosition(dt float32) {
	w := cq.World
	var p *Contact
	var deltaPosition y3d.Vec3
	for range PositionIterations {
		index := len(cq.contacts)
		max := float32(y3d.NearZero)
		for i := range cq.contacts {
			if cq.contacts[i].Penetration > max {
				max = cq.contacts[i].Penetration
				index = i
			}
		}
		if index == len(cq.contacts) {
			break
		}
		p = &cq.contacts[index]
		var ABody, BBody map[ywd.ComponentId]ywd.Component
		ABody = w.Gather(p.A,
			ywd.PositionComponent,
			ywd.OrientationComponent,
			ywd.VelocityComponent,
			ywd.AngularVelocityComponent,
			ywd.InverseMassComponent,
			ywd.InertiaTensorComponent)
		if p.B != ywd.NullEntity {
			BBody = w.Gather(p.B,
				ywd.PositionComponent,
				ywd.OrientationComponent,
				ywd.VelocityComponent,
				ywd.AngularVelocityComponent,
				ywd.InverseMassComponent,
				ywd.InertiaTensorComponent)
		}
		l, a := p.DoPositionChange(ABody, BBody)
		for i := range cq.contacts {
			c := &cq.contacts[i]
			if c.A == p.A {
				deltaPosition = y3d.Add(l[CONTACT_A],
					y3d.Cross(a[CONTACT_A], c.RelativePosition[CONTACT_A]))
				c.Penetration += -y3d.Dot(deltaPosition, c.Normal)
			}
			if c.A == p.B {
				deltaPosition = y3d.Add(l[CONTACT_B],
					y3d.Cross(a[CONTACT_B], c.RelativePosition[CONTACT_A]))
				c.Penetration += -y3d.Dot(deltaPosition, c.Normal)
			}
			if c.B != ywd.NullEntity && c.B == p.A {
				deltaPosition = y3d.Add(l[CONTACT_A],
					y3d.Cross(a[CONTACT_A], c.RelativePosition[CONTACT_B]))
				c.Penetration += y3d.Dot(deltaPosition, c.Normal)
			}
			if c.B != ywd.NullEntity && c.B == p.B {
				deltaPosition = y3d.Add(l[CONTACT_B],
					y3d.Cross(a[CONTACT_B], c.RelativePosition[CONTACT_B]))
				c.Penetration += y3d.Dot(deltaPosition, c.Normal)
			}
		}
	}

}

func (cq *ContactQueue) AdjustVelocity(dt float32) {
	w := cq.World
	var p *Contact
	var deltaVelocity y3d.Vec3
	for range VelocityIterations {
		index := len(cq.contacts)
		max := float32(y3d.NearZero)
		for i := range cq.contacts {
			if cq.contacts[i].DesiredVelovityChange > max {
				max = cq.contacts[i].DesiredVelovityChange
				index = i
			}
		}
		if index == len(cq.contacts) {
			break
		}
		p = &cq.contacts[index]
		var ABody, BBody map[ywd.ComponentId]ywd.Component
		ABody = w.Gather(p.A,
			ywd.VelocityComponent,
			ywd.AngularVelocityComponent,
			ywd.InverseMassComponent,
			ywd.InertiaTensorComponent)
		if p.B != ywd.NullEntity {
			BBody = w.Gather(p.B,
				ywd.VelocityComponent,
				ywd.AngularVelocityComponent,
				ywd.InverseMassComponent,
				ywd.InertiaTensorComponent)
		}
		l, a := p.DoVelocityChange(ABody, BBody)
		for i := range cq.contacts {
			c := &cq.contacts[i]
			if c.A == p.A {
				deltaVelocity = y3d.Add(l[CONTACT_A],
					y3d.Cross(a[CONTACT_A], c.RelativePosition[CONTACT_A]))
				c.ContactVelocity = y3d.Add(c.ContactVelocity,
					c.Basis.TransformTranspose(deltaVelocity))
				c.CalculateDesiredVelocityChange(dt)
			}
			if c.A == p.B {
				deltaVelocity = y3d.Add(l[CONTACT_B],
					y3d.Cross(a[CONTACT_B], c.RelativePosition[CONTACT_A]))
				c.ContactVelocity = y3d.Smul(y3d.Add(c.ContactVelocity,
					c.Basis.TransformTranspose(deltaVelocity)), -1.0)
				c.CalculateDesiredVelocityChange(dt)
			}
			if c.B != ywd.NullEntity && c.B == p.A {
				deltaVelocity = y3d.Add(l[CONTACT_A],
					y3d.Cross(a[CONTACT_A], c.RelativePosition[CONTACT_B]))
				c.ContactVelocity = y3d.Add(c.ContactVelocity,
					c.Basis.TransformTranspose(deltaVelocity))
				c.CalculateDesiredVelocityChange(dt)
			}
			if c.B != ywd.NullEntity && c.B == p.B {
				deltaVelocity = y3d.Add(l[CONTACT_B],
					y3d.Cross(a[CONTACT_B], c.RelativePosition[CONTACT_B]))
				c.ContactVelocity = y3d.Smul(y3d.Add(c.ContactVelocity,
					c.Basis.TransformTranspose(deltaVelocity)), -1.0)
				c.CalculateDesiredVelocityChange(dt)
			}
		}
	}
}

func (cq *ContactQueue) PushBack(contact Contact) {
	cq.mu.Lock()
	defer cq.mu.Unlock()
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

	PositionIterations = len(cq.contacts) * 2
	VelocityIterations = len(cq.contacts) * 2

	cq.PrepareContacts(dt)
	cq.AdjustPosition(dt)
	cq.AdjustVelocity(dt)

	cq.contacts = cq.contacts[:0]
}
