package ycore

import (
	"unsafe"

	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/go-gl/gl/v4.3-core/gl"
	"github.com/veandco/go-sdl2/sdl"
)

type ImguiSDL struct {
	io      imgui.IO
	win     *sdl.Window
	time    uint64
	pressed [3]bool // latches clicks shorter than one frame
}

type ImguiGL struct {
	prog, vao, vbo, ebo, fontTex uint32
	locTex, locProj              int32
	idxType                      uint32
	idxSize                      int
}

var sdlKeys = map[sdl.Scancode]imgui.Key{
	sdl.SCANCODE_TAB: imgui.KeyTab, sdl.SCANCODE_LEFT: imgui.KeyLeftArrow,
	sdl.SCANCODE_RIGHT: imgui.KeyRightArrow, sdl.SCANCODE_UP: imgui.KeyUpArrow,
	sdl.SCANCODE_DOWN: imgui.KeyDownArrow, sdl.SCANCODE_PAGEUP: imgui.KeyPageUp,
	sdl.SCANCODE_PAGEDOWN: imgui.KeyPageDown, sdl.SCANCODE_HOME: imgui.KeyHome,
	sdl.SCANCODE_END: imgui.KeyEnd, sdl.SCANCODE_INSERT: imgui.KeyInsert,
	sdl.SCANCODE_DELETE: imgui.KeyDelete, sdl.SCANCODE_BACKSPACE: imgui.KeyBackspace,
	sdl.SCANCODE_SPACE: imgui.KeySpace, sdl.SCANCODE_RETURN: imgui.KeyEnter,
	sdl.SCANCODE_KP_ENTER: imgui.KeyKeypadEnter, sdl.SCANCODE_ESCAPE: imgui.KeyEscape,
	sdl.SCANCODE_LCTRL: imgui.KeyLeftCtrl, sdl.SCANCODE_RCTRL: imgui.KeyRightCtrl,
	sdl.SCANCODE_LSHIFT: imgui.KeyLeftShift, sdl.SCANCODE_RSHIFT: imgui.KeyRightShift,
	sdl.SCANCODE_LALT: imgui.KeyLeftAlt, sdl.SCANCODE_RALT: imgui.KeyRightAlt,
	sdl.SCANCODE_LGUI: imgui.KeyLeftSuper, sdl.SCANCODE_RGUI: imgui.KeyRightSuper,
	sdl.SCANCODE_A: imgui.KeyA, sdl.SCANCODE_C: imgui.KeyC, sdl.SCANCODE_V: imgui.KeyV,
	sdl.SCANCODE_X: imgui.KeyX, sdl.SCANCODE_Y: imgui.KeyY, sdl.SCANCODE_Z: imgui.KeyZ,
}

func compile(src string, kind uint32) uint32 {
	s := gl.CreateShader(kind)
	csrc, free := gl.Strs(src)
	gl.ShaderSource(s, 1, csrc, nil)
	free()
	gl.CompileShader(s)
	return s
}

func link(v, f uint32) uint32 {
	p := gl.CreateProgram()
	gl.AttachShader(p, v)
	gl.AttachShader(p, f)
	gl.LinkProgram(p)
	gl.DeleteShader(v)
	gl.DeleteShader(f)
	return p
}

func setCap(c uint32, on bool) {
	if on {
		gl.Enable(c)
	} else {
		gl.Disable(c)
	}
}

func NewImguiSDL(io imgui.IO, win *sdl.Window) *ImguiSDL {
	sdl.StartTextInput()
	return &ImguiSDL{io: io, win: win}
}

func (p *ImguiSDL) ProcessEvent(e sdl.Event) bool {
	switch ev := e.(type) {
	case *sdl.MouseMotionEvent:
		p.io.AddMousePosEvent(float32(ev.X), float32(ev.Y))
		return p.io.WantCaptureMouse()
	case *sdl.MouseWheelEvent:
		p.io.AddMouseWheelEvent(float32(ev.X), float32(ev.Y))
		return p.io.WantCaptureMouse()
	case *sdl.MouseButtonEvent:
		btn := map[uint8]int32{sdl.BUTTON_LEFT: 0, sdl.BUTTON_RIGHT: 1, sdl.BUTTON_MIDDLE: 2}
		if b, ok := btn[ev.Button]; ok {
			p.io.AddMouseButtonEvent(b, ev.Type == sdl.MOUSEBUTTONDOWN)
		}
		return p.io.WantCaptureMouse()
	case *sdl.TextInputEvent:
		p.io.AddInputCharactersUTF8(ev.GetText())
		return p.io.WantCaptureKeyboard()
	case *sdl.KeyboardEvent:
		down := ev.Type == sdl.KEYDOWN
		mod := sdl.GetModState()
		p.io.AddKeyEvent(imgui.ModCtrl, mod&sdl.KMOD_CTRL != 0)
		p.io.AddKeyEvent(imgui.ModShift, mod&sdl.KMOD_SHIFT != 0)
		p.io.AddKeyEvent(imgui.ModAlt, mod&sdl.KMOD_ALT != 0)
		p.io.AddKeyEvent(imgui.ModSuper, mod&sdl.KMOD_GUI != 0)
		if k, ok := sdlKeys[ev.Keysym.Scancode]; ok {
			p.io.AddKeyEvent(k, down)
		}
		return p.io.WantCaptureKeyboard()
	}
	return false
}
func (p *ImguiSDL) NewFrame() {
	w, h := p.win.GetSize()
	fw, fh := p.win.GLGetDrawableSize()
	p.io.SetDisplaySize(imgui.Vec2{X: float32(w), Y: float32(h)})
	if w > 0 && h > 0 {
		p.io.SetDisplayFramebufferScale(imgui.Vec2{X: float32(fw) / float32(w), Y: float32(fh) / float32(h)})
	}

	now := sdl.GetPerformanceCounter()
	dt := float32(1.0 / 60.0)
	if p.time > 0 {
		dt = float32(now-p.time) / float32(sdl.GetPerformanceFrequency())
	}
	p.io.SetDeltaTime(dt)
	p.time = now
}

func NewImguiGL(io imgui.IO) *ImguiGL {
	io.SetBackendFlags(io.BackendFlags() |
		imgui.BackendFlagsRendererHasVtxOffset |
		imgui.BackendFlagsRendererHasTextures)
	io.SetBackendRendererName("my-gl3")
	r := &ImguiGL{}
	r.prog = link(compile(ImguiVS, gl.VERTEX_SHADER), compile(ImguiFS, gl.FRAGMENT_SHADER))
	r.locTex = gl.GetUniformLocation(r.prog, gl.Str("Texture\x00"))
	r.locProj = gl.GetUniformLocation(r.prog, gl.Str("ProjMtx\x00"))

	gl.GenVertexArrays(1, &r.vao)
	gl.GenBuffers(1, &r.vbo)
	gl.GenBuffers(1, &r.ebo)
	gl.BindVertexArray(r.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)

	stride, posOff, uvOff, colOff := imgui.VertexBufferLayout()
	pos := uint32(gl.GetAttribLocation(r.prog, gl.Str("Position\x00")))
	uv := uint32(gl.GetAttribLocation(r.prog, gl.Str("UV\x00")))
	col := uint32(gl.GetAttribLocation(r.prog, gl.Str("Color\x00")))
	gl.EnableVertexAttribArray(pos)
	gl.EnableVertexAttribArray(uv)
	gl.EnableVertexAttribArray(col)
	gl.VertexAttribPointerWithOffset(pos, 2, gl.FLOAT, false, int32(stride), uintptr(posOff))
	gl.VertexAttribPointerWithOffset(uv, 2, gl.FLOAT, false, int32(stride), uintptr(uvOff))
	gl.VertexAttribPointerWithOffset(col, 4, gl.UNSIGNED_BYTE, true, int32(stride), uintptr(colOff))
	gl.BindVertexArray(0)

	r.idxSize = imgui.IndexBufferLayout()
	r.idxType = gl.UNSIGNED_SHORT
	if r.idxSize == 4 {
		r.idxType = gl.UNSIGNED_INT
	}
	return r
}

func (r *ImguiGL) updateTexture(tex *imgui.TextureData) {
	switch tex.Status() {
	case imgui.TextureStatusWantCreate:
		var id uint32
		gl.GenTextures(1, &id)
		gl.BindTexture(gl.TEXTURE_2D, id)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
		gl.PixelStorei(gl.UNPACK_ROW_LENGTH, 0)
		gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, tex.Width(), tex.Height(), 0,
			gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(tex.Pixels()))
		tex.SetTexID(imgui.TextureID(id))
		tex.SetStatus(imgui.TextureStatusOK)
		gl.BindTexture(gl.TEXTURE_2D, 0)

	case imgui.TextureStatusWantUpdates:
		rect := tex.UpdateRect()
		x, y := int32(rect.X()), int32(rect.Y())
		gl.BindTexture(gl.TEXTURE_2D, uint32(tex.TexID()))
		gl.PixelStorei(gl.UNPACK_ROW_LENGTH, tex.Width())
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, x, y, int32(rect.W()), int32(rect.H()),
			gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(tex.PixelsAt(x, y)))
		gl.PixelStorei(gl.UNPACK_ROW_LENGTH, 0)
		tex.SetStatus(imgui.TextureStatusOK)

	case imgui.TextureStatusWantDestroy:
		if tex.UnusedFrames() > 0 {
			id := uint32(tex.TexID())
			gl.DeleteTextures(1, &id)
			tex.SetTexID(0)
			tex.SetStatus(imgui.TextureStatusDestroyed)
		}
	}
}

func (r *ImguiGL) Render(dd *imgui.DrawData) {
	pos, size, scale := dd.DisplayPos(), dd.DisplaySize(), dd.FramebufferScale()
	fbW, fbH := size.X*scale.X, size.Y*scale.Y
	if fbW <= 0 || fbH <= 0 {
		return
	}

	// Save the GL state your renderer cares about
	var lastProg, lastTex, lastVAO, lastAB int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &lastProg)
	gl.GetIntegerv(gl.TEXTURE_BINDING_2D, &lastTex)
	gl.GetIntegerv(gl.VERTEX_ARRAY_BINDING, &lastVAO)
	gl.GetIntegerv(gl.ARRAY_BUFFER_BINDING, &lastAB)
	var lastViewport [4]int32
	gl.GetIntegerv(gl.VIEWPORT, &lastViewport[0])
	blend, cull, depth, scissor := gl.IsEnabled(gl.BLEND), gl.IsEnabled(gl.CULL_FACE),
		gl.IsEnabled(gl.DEPTH_TEST), gl.IsEnabled(gl.SCISSOR_TEST)

	// Texture create/update/destroy requests (font atlas grows on demand)
	if texs := dd.Textures(); texs.Size > 0 {
		for i, t := range texs.Slice() {
			_ = i
			r.updateTexture(&t)
		}
	}

	gl.Enable(gl.BLEND)
	gl.BlendEquation(gl.FUNC_ADD)
	gl.BlendFuncSeparate(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
	gl.Disable(gl.CULL_FACE)
	gl.Disable(gl.DEPTH_TEST)
	gl.Enable(gl.SCISSOR_TEST)
	gl.Viewport(0, 0, int32(fbW), int32(fbH))

	L, R, T, B := pos.X, pos.X+size.X, pos.Y, pos.Y+size.Y
	ortho := [16]float32{
		2 / (R - L), 0, 0, 0,
		0, 2 / (T - B), 0, 0,
		0, 0, -1, 0,
		(R + L) / (L - R), (T + B) / (B - T), 0, 1,
	}
	gl.UseProgram(r.prog)
	gl.Uniform1i(r.locTex, 0)
	gl.UniformMatrix4fv(r.locProj, 1, false, &ortho[0])
	gl.BindVertexArray(r.vao)
	gl.ActiveTexture(gl.TEXTURE0)

	for _, list := range dd.CommandLists() {
		vb, vbSize := list.GetVertexBuffer()
		ib, ibSize := list.GetIndexBuffer()
		gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
		gl.BufferData(gl.ARRAY_BUFFER, vbSize, vb, gl.STREAM_DRAW)
		gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, r.ebo)
		gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, ibSize, ib, gl.STREAM_DRAW)

		for _, cmd := range list.Commands() {
			if cmd.HasUserCallback() {
				cmd.CallUserCallback(list)
				continue
			}
			c := cmd.ClipRect()
			minX, minY := (c.X-pos.X)*scale.X, (c.Y-pos.Y)*scale.Y
			maxX, maxY := (c.Z-pos.X)*scale.X, (c.W-pos.Y)*scale.Y
			if maxX <= minX || maxY <= minY {
				continue
			}
			gl.Scissor(int32(minX), int32(fbH-maxY), int32(maxX-minX), int32(maxY-minY))
			gl.BindTexture(gl.TEXTURE_2D, uint32(cmd.TexID()))
			gl.DrawElementsBaseVertexWithOffset(gl.TRIANGLES, int32(cmd.ElemCount()), r.idxType,
				uintptr(int(cmd.IdxOffset())*r.idxSize), int32(cmd.VtxOffset()))
		}
	}

	// Restore
	gl.UseProgram(uint32(lastProg))
	gl.BindTexture(gl.TEXTURE_2D, uint32(lastTex))
	gl.BindVertexArray(uint32(lastVAO))
	gl.BindBuffer(gl.ARRAY_BUFFER, uint32(lastAB))
	gl.Viewport(lastViewport[0], lastViewport[1], lastViewport[2], lastViewport[3])
	setCap(gl.BLEND, blend)
	setCap(gl.CULL_FACE, cull)
	setCap(gl.DEPTH_TEST, depth)
	setCap(gl.SCISSOR_TEST, scissor)
}

type Editor struct {
	ImSDL *ImguiSDL
	ImGL  *ImguiGL
	ImIO  *imgui.IO
}

func NewEditor(win *sdl.Window) *Editor {
	imgui.CreateContext()
	io := imgui.CurrentIO()
	e := &Editor{
		ImIO:  io,
		ImSDL: NewImguiSDL(*io, win),
		ImGL:  NewImguiGL(*io),
	}
	err := CheckError()
	if err != nil {
		panic(err)
	}
	return e
}
func (e *Editor) NewFrame() {
	e.ImSDL.NewFrame()
}
func (e *Editor) Render() {
	e.ImGL.Render(imgui.CurrentDrawData())
}

func (e *Editor) Destroy() {
	defer imgui.DestroyContext()
}
