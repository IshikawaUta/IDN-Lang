package vm

import (
	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func (v *VM) currentOwnerClass() *object.Kelas {
	if len(v.frames) == 0 {
		return nil
	}
	return v.frames[len(v.frames)-1].owner
}

func (v *VM) currentReturnType() string {
	if len(v.frames) == 0 {
		return ""
	}
	return v.frames[len(v.frames)-1].returnType
}

func vmBuiltinTypeMatches(typeName string, value object.Value) (matches, known bool) {
	if typeName == "Angka" {
		kind := object.TypeName(value)
		return kind == "angka" || kind == "bulat", true
	}
	expected, ok := map[string]string{
		"Bulat": "bulat", "Teks": "teks", "Boolean": "boolean", "Kosong": "kosong",
		"Daftar": "daftar", "Peta": "peta", "Fungsi": "fungsi", "Kelas": "kelas",
		"Instans": "instans", "Modul": "modul", "Rentang": "rentang",
		"Enum": "enum", "Antarmuka": "antarmuka",
	}[typeName]
	if !ok {
		return false, false
	}
	return object.TypeName(value) == expected, true
}

func (v *VM) checkType(pos position, value object.Value, typeName string, env *object.Environment) *evaluator.RuntimeError {
	if typeName == "" {
		return nil
	}
	if matched, ok := vmBuiltinTypeMatches(typeName, value); ok {
		if matched {
			return nil
		}
		return v.newError(pos, "tipe %s tidak sesuai anotasi %s", typeLabel(value), typeName)
	}
	target, ok := env.Get(typeName)
	if !ok {
		if class := object.BuiltinErrorClass(typeName); class != nil {
			target = class
			ok = true
		}
	}
	if !ok {
		return v.newError(pos, "tipe anotasi '%s' tidak dikenal", typeName)
	}
	switch expected := target.(type) {
	case *object.Kelas:
		if instance, isInstance := value.(*object.Instans); isInstance && object.IsSubclass(instance.Kelas, expected) {
			return nil
		}
	case *object.Interface:
		if instance, isInstance := value.(*object.Instans); isInstance && instance.Kelas.Implements(expected) {
			return nil
		}
	case *object.EnumType:
		if enumValue, isEnum := value.(*object.EnumValue); isEnum && enumValue.Enum == expected {
			return nil
		}
	default:
		return v.newError(pos, "tipe anotasi '%s' tidak dikenal", typeName)
	}
	return v.newError(pos, "tipe %s tidak sesuai anotasi %s", typeLabel(value), typeName)
}

func (v *VM) matchCatch(pos position, err *evaluator.RuntimeError, typeName string, env *object.Environment) (bool, *evaluator.RuntimeError) {
	if typeName == "" {
		return true, nil
	}
	var target *object.Kelas
	if value, ok := env.Get(typeName); ok {
		if class, isClass := value.(*object.Kelas); isClass {
			target = class
		}
	}
	if target == nil {
		target = object.BuiltinErrorClass(typeName)
	}
	if target == nil {
		return false, v.newError(pos, "tipe error '%s' tidak dikenal", typeName)
	}
	if err.IsThrow {
		if instance, isInstance := err.Thrown.(*object.Instans); isInstance {
			return object.IsSubclass(instance.Kelas, target), nil
		}
		return false, nil
	}
	return object.ErrorClassMatchesName(err.ErrorClass, target), nil
}

func (v *VM) bindParamValue(pos position, spec *ast.Param, value object.Value, env *object.Environment) *evaluator.RuntimeError {
	if spec.TypeName != "" {
		if err := v.checkType(positionOf(spec.Name), value, spec.TypeName, env); err != nil {
			return err
		}
	}
	if err := env.DefineTyped(spec.Name.Value, value, spec.TypeName); err != nil {
		return v.newError(positionOf(spec.Name), "%s", err.Error())
	}
	return nil
}

func setStaticFieldVM(kelas *object.Kelas, name string, value object.Value) {
	for current := kelas; current != nil; current = current.Parent {
		if _, ok := current.StaticFields[name]; ok {
			current.StaticFields[name] = value
			return
		}
	}
	kelas.StaticFields[name] = value
}

func (v *VM) checkSetFieldReceiver(pos position, receiver object.Value, field string) *evaluator.RuntimeError {
	switch value := receiver.(type) {
	case *object.Instans:
		if owner := value.Kelas.PrivateFieldOwner(field); owner != nil && v.currentOwnerClass() != owner {
			return v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
		}
		return nil
	case *object.Kelas:
		if _, exists := value.LookupStaticField(field); !exists {
			return v.newError(pos, "kelas '%s' tidak memiliki field '%s'", value.Name, field)
		}
		if owner := value.StaticPrivateOwner(field); owner != nil && v.currentOwnerClass() != owner {
			return v.newError(pos, "field '%s' bersifat privat pada kelas %s", field, owner.Name)
		}
		return nil
	default:
		return v.newError(pos, "tidak dapat mengatur field '%s' pada nilai bertipe %s", field, typeLabel(receiver))
	}
}

func (v *VM) setFieldValue(pos position, receiver object.Value, field string, value object.Value, env *object.Environment) *evaluator.RuntimeError {
	switch target := receiver.(type) {
	case *object.Instans:
		if typeName, ok := target.Kelas.FieldType(field); ok {
			if err := v.checkType(pos, value, typeName, env); err != nil {
				return err
			}
		}
		target.Fields[field] = value
		return nil
	case *object.Kelas:
		if typeName, ok := target.StaticFieldType(field); ok {
			if err := v.checkType(pos, value, typeName, env); err != nil {
				return err
			}
		}
		setStaticFieldVM(target, field, value)
		return nil
	default:
		return v.newError(pos, "tidak dapat mengatur field '%s' pada nilai bertipe %s", field, typeLabel(receiver))
	}
}
