package ycore

import (
	"bytes"
	"slices"
	"yam/y3d"
	"yam/yphy"
	"yam/ywd"
)

func AddEntityRenderableData(
	world *ywd.World,
	ent ywd.EntityId,
	vertexType string,
	scale y3d.Vec3,
	v, i, p *bytes.Buffer, vm *VertexCacheManager) error {
	cmd := DrawCommand{}
	vid, err := vm.LoadCache(vertexType, v, i, p, &cmd)
	if err != nil {
		return err
	}
	renderable := Renderable{
		DrawCmd:       cmd,
		VertexType:    vertexType,
		VertexCacheId: vid,
		RenderParams: PerObjectRenderState{
			Alpha: 1.0,
		},
		//	I: i,
		//		V: v,
		//		P: p,
	}
	format := vm.Formats[vertexType]
	stride := vm.Strides[vertexType]
	box := yphy.BoundBox(int(stride), int(format[0].RelativeOffset), v, i)
	world.AddComponent(ent, ywd.BoundingVolumeComponent, box)
	world.AddComponent(ent, ywd.RenderableComponent, renderable)
	world.AddComponent(ent, ywd.ScaleComponent, scale)
	return nil
}

func AddScaleCompoment(world *ywd.World,
	ent ywd.EntityId, scale float32) {
	world.AddComponent(ent, ywd.ScaleComponent, y3d.Vec3{X: scale, Y: scale, Z: scale})
}

func AddEntityMoveData(
	world *ywd.World,
	ent ywd.EntityId,
	pos y3d.Vec3,
	orientation y3d.Quaternion,
) {
	world.AddComponent(ent, ywd.MoveComponent, &Move{})
	world.AddComponent(ent, ywd.TransformComponent, y3d.NewTransform())
	world.AddComponent(ent, ywd.PositionComponent, pos)
	world.AddComponent(ent, ywd.OrientationComponent, orientation)
}

func AddEntityAsInstance(w *ywd.World, holder ywd.EntityId, instance ywd.EntityId) {
	if !w.HasComponent(holder, ywd.InstanceComponent) {
		instances := make([]ywd.EntityId, 0)
		instances = append(instances, instance)
		slices.Sort(instances)
		box := w.GetComponent(holder, ywd.BoundingVolumeComponent).(yphy.Box)
		w.AddComponent(instance, ywd.BoundingVolumeComponent, box)
		w.AddComponent(holder, ywd.InstanceComponent, instances)
		w.AddComponent(instance, ywd.InstanceOfComponent, holder)
		return
	}
	instances := w.GetComponent(holder, ywd.InstanceComponent).([]ywd.EntityId)
	instances = append(instances, instance)
	slices.Sort(instances)
	box := w.GetComponent(holder, ywd.BoundingVolumeComponent).(yphy.Box)
	w.AddComponent(instance, ywd.BoundingVolumeComponent, box)
	w.SetComponent(holder, ywd.InstanceComponent, instances)
	w.AddComponent(instance, ywd.InstanceOfComponent, holder)
}

func AddEntityTransformData(
	world *ywd.World,
	ent ywd.EntityId,
	transform y3d.Transform) {
	world.AddComponent(ent, ywd.TransformComponent, transform)
}

func AddRigidBody(w *ywd.World, e ywd.EntityId,
	c yphy.Collider,
	velocity y3d.Vec3,
	angularVelocity y3d.Vec3,
	mass float32,
	inertiaTensor y3d.Mat3,
) {
	w.AddComponent(e, ywd.ColliderComponent, c)
	w.AddComponent(e, ywd.ForceComponent, y3d.Vec3{})
	w.AddComponent(e, ywd.TorqueComponent, y3d.Vec3{})
	w.AddComponent(e, ywd.LastFrameAccelerationComponent, y3d.Vec3{})
	w.AddComponent(e, ywd.VelocityComponent, velocity)
	w.AddComponent(e, ywd.AngularVelocityComponent, angularVelocity)
	w.AddComponent(e, ywd.InverseMassComponent, float32(1.0/mass))
	w.AddComponent(e, ywd.AccelerationComponent, w.Gravity)
	w.AddComponent(e, ywd.InertiaTensorComponent, yphy.NewInertiaTensor(inertiaTensor))
}
