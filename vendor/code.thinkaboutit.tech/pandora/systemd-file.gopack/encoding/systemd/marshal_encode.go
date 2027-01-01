package systemd

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
)

// Marshaler allows custom types to control their own systemd representation.
type Marshaler interface {
	MarshalSystemd() (string, error)
}

// Marshal serializes v into systemd unit file format bytes.
func Marshal(v any) ([]byte, error) {
	if m, ok := v.(Marshaler); ok {
		s, err := m.MarshalSystemd()
		return []byte(s), err
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Struct:
		return marshalStruct(rv)
	case reflect.Map:
		return marshalMap(rv)
	default:
		return nil, fmt.Errorf("systemd: Marshal requires struct or map, got %s", rv.Kind())
	}
}

func marshalMap(rv reflect.Value) ([]byte, error) {
	if rv.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("systemd: map key must be string, got %s", rv.Type().Key())
	}

	fileNode := &FileNode{
		Sections: []*SectionNode{},
	}

	// Sort map keys for deterministic, reproducible output
	sectionKeys := rv.MapKeys()
	sort.Slice(sectionKeys, func(i, j int) bool {
		return sectionKeys[i].String() < sectionKeys[j].String()
	})

	for _, secKeyVal := range sectionKeys {
		secName := secKeyVal.String()
		secVal := rv.MapIndex(secKeyVal)

		// Unwrap interface{} if present
		if secVal.Kind() == reflect.Interface {
			secVal = secVal.Elem()
		}

		if secVal.Kind() != reflect.Map {
			return nil, fmt.Errorf("systemd: section [%s] must be a map, got %s", secName, secVal.Kind())
		}

		secNode := &SectionNode{
			Text:        new("[" + secName + "]"),
			Assignments: []*AssignNode{},
		}

		innerKeys := secVal.MapKeys()
		sort.Slice(innerKeys, func(i, j int) bool {
			return innerKeys[i].String() < innerKeys[j].String()
		})

		for _, kVal := range innerKeys {
			kName := kVal.String()
			vVal := secVal.MapIndex(kVal)

			if vVal.Kind() == reflect.Interface {
				vVal = vVal.Elem()
			}

			// Handle multi-value slice keys ([]string, []any, etc.)
			if vVal.Kind() == reflect.Slice {
				for i := 0; i < vVal.Len(); i++ {
					valStr, err := formatValue(vVal.Index(i))
					if err != nil {
						return nil, err
					}
					secNode.Assignments = append(secNode.Assignments, &AssignNode{
						Name:  new(kName),
						Value: &ValueNode{Value: new(valStr)},
					})
				}
				continue
			}

			valStr, err := formatValue(vVal)
			if err != nil {
				return nil, err
			}

			secNode.Assignments = append(secNode.Assignments, &AssignNode{
				Name:  new(kName),
				Value: &ValueNode{Value: new(valStr)},
			})
		}

		if len(secNode.Assignments) > 0 {
			fileNode.Sections = append(fileNode.Sections, secNode)
		}
	}

	return []byte(strings.TrimSpace(fileNode.String()) + "\n"), nil
}

func marshalStruct(rv reflect.Value) ([]byte, error) {
	fileNode := &FileNode{
		Sections: []*SectionNode{},
	}

	rvType := rv.Type()
	for i := 0; i < rv.NumField(); i++ {
		fieldType := rvType.Field(i)
		opts := parseTag(fieldType)

		if opts.ignore || !fieldType.IsExported() {
			continue
		}

		fieldVal := rv.Field(i)
		if opts.omitempty && fieldVal.IsZero() {
			continue
		}

		if fieldVal.Kind() == reflect.Pointer {
			if fieldVal.IsNil() {
				continue
			}
			fieldVal = fieldVal.Elem()
		}

		if fieldVal.Kind() != reflect.Struct {
			continue
		}

		secNode := &SectionNode{
			Text:        new("[" + opts.name + "]"),
			Assignments: []*AssignNode{},
		}

		structType := fieldVal.Type()
		for j := 0; j < fieldVal.NumField(); j++ {
			innerField := structType.Field(j)
			innerOpts := parseTag(innerField)

			if innerOpts.ignore || !innerField.IsExported() {
				continue
			}

			innerVal := fieldVal.Field(j)
			if innerOpts.omitempty && innerVal.IsZero() {
				continue
			}

			if innerVal.Kind() == reflect.Slice {
				if innerOpts.omitempty && innerVal.Len() == 0 {
					continue
				}
				for k := 0; k < innerVal.Len(); k++ {
					valStr, err := formatValue(innerVal.Index(k))
					if err != nil {
						return nil, err
					}
					secNode.Assignments = append(secNode.Assignments, &AssignNode{
						Name:  new(innerOpts.name),
						Value: &ValueNode{Value: new(valStr)},
					})
				}
				continue
			}

			valStr, err := formatValue(innerVal)
			if err != nil {
				return nil, err
			}

			secNode.Assignments = append(secNode.Assignments, &AssignNode{
				Name:  new(innerOpts.name),
				Value: &ValueNode{Value: new(valStr)},
			})
		}

		if len(secNode.Assignments) > 0 {
			fileNode.Sections = append(fileNode.Sections, secNode)
		}
	}

	return []byte(strings.TrimSpace(fileNode.String()) + "\n"), nil
}

func formatValue(val reflect.Value) (string, error) {
	if val.Kind() == reflect.Interface {
		val = val.Elem()
	}

	if val.IsValid() && val.CanInterface() {
		if m, ok := val.Interface().(Marshaler); ok {
			return m.MarshalSystemd()
		}
	}

	if !val.IsValid() {
		return "", nil
	}

	switch val.Kind() {
	case reflect.String:
		return val.String(), nil
	case reflect.Bool:
		if val.Bool() {
			return "true", nil
		}
		return "false", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if val.Type() == reflect.TypeOf(time.Duration(0)) {
			return time.Duration(val.Int()).String(), nil
		}
		return fmt.Sprintf("%d", val.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fmt.Sprintf("%d", val.Uint()), nil
	default:
		return fmt.Sprintf("%v", val.Interface()), nil
	}
}
