package y3d

const (
	POINT_LIGHT = 1 << iota
	DIR_LIGHT
	SPOT_LIGHT
	AMBIENT_LIGHT
)

const (
	DEFAULT_CONSTANT  = 1.0
	DEFAULT_LINEAR    = 0.7
	DEFAULT_QUADRATIC = 1.8
	DEFAULT_DARK      = (256 / 5.0)
)

type Light struct {
	Pos         Vec4
	Color       Vec4
	Constant    float32
	Linear      float32
	Exponential float32
	Flag        uint32
}

func (l *Light) GetTransform() Mat4 {
	switch l.Flag {
	case l.Flag & POINT_LIGHT:
		return LookAt(Vec3{l.Pos.X, l.Pos.Y, l.Pos.Z}, Vec3{}, UNIT_Y)
	case l.Flag & DIR_LIGHT:
		return LookAt(Vec3{}, Vec3{}, UNIT_Y)
	}
	return Identity4x4
}

func (p *Light) SetFlag(flag uint32) {
	p.Flag |= flag
}

func (p *Light) ClearFlag(flag uint32) {
	p.Flag &^= flag
}
