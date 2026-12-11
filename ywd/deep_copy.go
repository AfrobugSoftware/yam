package ywd

import (
	"reflect"
	"unsafe"
)

// AI - GENERATED
// It was the last resort

type DeepCopier interface {
	DeepCopy() any
}

var deepCopierType = reflect.TypeFor[DeepCopier]()

func DeepCopy[T any](src T) T {
	return deepCopyAny(src).(T)
}
func deepCopyAny(src any) any {
	if src == nil {
		return nil
	}
	v := reflect.ValueOf(src)
	c := copier{seen: make(map[ptrKey]reflect.Value)}
	dst := reflect.New(v.Type()).Elem()
	c.copy(dst, v)
	return dst.Interface()
}

type ptrKey struct {
	addr uintptr
	typ  reflect.Type
}

type copier struct {
	seen map[ptrKey]reflect.Value
}

func (c *copier) copy(dst, src reflect.Value) {
	if src.CanInterface() && src.Type().Implements(deepCopierType) &&
		!(src.Kind() == reflect.Pointer && src.IsNil()) {
		dst.Set(reflect.ValueOf(src.Interface().(DeepCopier).DeepCopy()))
		return
	}

	switch src.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		key := ptrKey{src.Pointer(), src.Type()}
		if p, ok := c.seen[key]; ok {
			dst.Set(p)
			return
		}
		p := reflect.New(src.Type().Elem())
		c.seen[key] = p
		c.copy(p.Elem(), src.Elem())
		dst.Set(p)

	case reflect.Interface:
		if src.IsNil() {
			return
		}
		inner := src.Elem()
		cp := reflect.New(inner.Type()).Elem()
		c.copy(cp, inner)
		dst.Set(cp)

	case reflect.Struct:
		if !src.CanAddr() {
			tmp := reflect.New(src.Type()).Elem()
			tmp.Set(src)
			src = tmp
		}
		for i := 0; i < src.NumField(); i++ {
			c.copy(exposed(dst.Field(i)), exposed(src.Field(i)))
		}

	case reflect.Slice:
		if src.IsNil() {
			return
		}
		ns := reflect.MakeSlice(src.Type(), src.Len(), src.Cap())
		for i := 0; i < src.Len(); i++ {
			c.copy(ns.Index(i), src.Index(i))
		}
		dst.Set(ns)

	case reflect.Array:
		for i := 0; i < src.Len(); i++ {
			c.copy(dst.Index(i), src.Index(i))
		}

	case reflect.Map:
		if src.IsNil() {
			return
		}
		t := src.Type()
		nm := reflect.MakeMapWithSize(t, src.Len())
		it := src.MapRange()
		for it.Next() {
			k := reflect.New(t.Key()).Elem()
			c.copy(k, it.Key())
			val := reflect.New(t.Elem()).Elem()
			c.copy(val, it.Value())
			nm.SetMapIndex(k, val)
		}
		dst.Set(nm)

	default:
		dst.Set(src)
	}
}

func exposed(v reflect.Value) reflect.Value {
	if v.CanInterface() {
		return v
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}
