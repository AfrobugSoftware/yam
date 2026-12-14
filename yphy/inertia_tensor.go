package yphy

import "yam/y3d"

type InertiaTensor struct {
	Local y3d.Mat3
	World y3d.Mat3
}

func (it *InertiaTensor) InverseTransform(v y3d.Vec3) y3d.Vec3 {
	return it.World.MulVec3(v)
}
func NewInertiaTensor(tensor y3d.Mat3) InertiaTensor {
	i := tensor.Inverse()
	return InertiaTensor{
		Local: i,
		World: i,
	}
}

func (it *InertiaTensor) GetInertialTensorWorld() y3d.Mat3 {
	m := it.World
	return m.Inverse()
}

//this transform should only orient the tensor
//there is no scale or translation
// MbMaMb-1 => M * L * Mt
func (it *InertiaTensor) Transform(q y3d.Quaternion) {
	m := q.RotMat()
	//it.World = m.Mul(it.Local)
	t4 := m[0]*it.Local[0] + m[3]*it.Local[3] + m[6]*it.Local[6]
	t9 := m[0]*it.Local[1] + m[3]*it.Local[4] + m[6]*it.Local[7]
	t14 := m[0]*it.Local[2] + m[3]*it.Local[5] + m[6]*it.Local[8]

	t28 := m[1]*it.Local[0] + m[4]*it.Local[3] + m[7]*it.Local[6]
	t33 := m[1]*it.Local[1] + m[4]*it.Local[4] + m[7]*it.Local[7]
	t38 := m[1]*it.Local[2] + m[4]*it.Local[5] + m[7]*it.Local[8]

	t52 := m[2]*it.Local[0] + m[5]*it.Local[3] + m[8]*it.Local[6]
	t57 := m[2]*it.Local[1] + m[5]*it.Local[4] + m[8]*it.Local[7]
	t62 := m[2]*it.Local[2] + m[5]*it.Local[5] + m[8]*it.Local[8]

	it.World[0] = t4*m[0] + t9*m[3] + t14*m[6]
	it.World[1] = t4*m[1] + t9*m[4] + t14*m[7]
	it.World[2] = t4*m[2] + t9*m[5] + t14*m[8]
	it.World[3] = t28*m[0] + t33*m[3] + t38*m[6]
	it.World[4] = t28*m[1] + t33*m[4] + t38*m[7]
	it.World[5] = t28*m[2] + t33*m[5] + t38*m[8]
	it.World[6] = t52*m[0] + t57*m[3] + t62*m[6]
	it.World[7] = t52*m[1] + t57*m[4] + t62*m[7]
	it.World[8] = t52*m[2] + t57*m[5] + t62*m[8]
}

func CuboidTensor(mass float32, d y3d.Vec3) y3d.Mat3 {
	twelveth := float32(1.0 / 12.0)
	return y3d.Mat3{
		twelveth * mass * (d.Y*d.Y + d.Z*d.Z), 0, 0,
		0, twelveth * mass * (d.X*d.X + d.Z*d.Z), 0,
		0, 0, twelveth * mass * (d.X*d.X + d.Y*d.Y),
	}
}

//sphere with contant density
func SphereTensor(mass, radius float32) y3d.Mat3 {
	d := float32(2.0/5.0) * mass * radius * radius
	return y3d.Mat3{
		d, 0, 0,
		0, d, 0,
		0, 0, d,
	}
}
