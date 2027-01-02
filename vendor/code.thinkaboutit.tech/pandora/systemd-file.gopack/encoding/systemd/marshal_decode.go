package systemd

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// systemdDurationUnits maps the unit spellings accepted by systemd's
// time span syntax (systemd.time(7)) to their Go duration equivalent.
var systemdDurationUnits = map[string]time.Duration{
	"us":      time.Microsecond,
	"usec":    time.Microsecond,
	"ms":      time.Millisecond,
	"msec":    time.Millisecond,
	"s":       time.Second,
	"sec":     time.Second,
	"second":  time.Second,
	"seconds": time.Second,
	"m":       time.Minute,
	"min":     time.Minute,
	"minute":  time.Minute,
	"minutes": time.Minute,
	"h":       time.Hour,
	"hr":      time.Hour,
	"hour":    time.Hour,
	"hours":   time.Hour,
	"d":       24 * time.Hour,
	"day":     24 * time.Hour,
	"days":    24 * time.Hour,
	"w":       7 * 24 * time.Hour,
	"week":    7 * 24 * time.Hour,
	"weeks":   7 * 24 * time.Hour,
}

var systemdDurationComponentRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)([a-zA-Z]*)$`)

// parseSystemdDuration parses a duration value that may use either Go's
// native time.Duration syntax (e.g. "300ms", "1h30m", "-1.5h") or systemd's
// time span syntax from systemd.time(7) (e.g. a bare number interpreted as
// seconds, unit spellings such as "min" or "sec", and space-separated
// compound spans like "1min 30s"). This is not a systemd-only library, so
// both notations are accepted for any file that happens to use them.
func parseSystemdDuration(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty duration")
	}

	// Prefer Go's own parser first: it already covers plain and compound
	// forms like "300ms" or "1h30m" that the systemd grammar below does
	// not (systemd requires whitespace between compound components).
	if d, err := time.ParseDuration(raw); err == nil {
		return d, nil
	}

	components := strings.Fields(raw)
	var total time.Duration
	for _, component := range components {
		match := systemdDurationComponentRe.FindStringSubmatch(component)
		if match == nil {
			return 0, fmt.Errorf("invalid duration component %q", component)
		}

		numStr, unitStr := match[1], match[2]
		num, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid duration number %q: %w", numStr, err)
		}

		unit := time.Second
		if unitStr != "" {
			u, ok := systemdDurationUnits[strings.ToLower(unitStr)]
			if !ok {
				return 0, fmt.Errorf("unknown duration unit %q", unitStr)
			}
			unit = u
		} else if len(components) > 1 {
			return 0, fmt.Errorf("missing unit in compound duration %q", raw)
		}

		total += time.Duration(num * float64(unit))
	}

	return total, nil
}

// Unmarshaler allows custom types to control their own systemd value decoding.
type Unmarshaler interface {
	UnmarshalSystemd(value string) error
}

// Unmarshal parses systemd unit file bytes into the value pointed to by v.
func Unmarshal(data []byte, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return errors.New("systemd: Unmarshal(non-pointer or nil " + reflect.TypeOf(v).String() + ")")
	}

	if u, ok := v.(Unmarshaler); ok {
		return u.UnmarshalSystemd(string(data))
	}

	parser := NewParserFromMemory("", string(data))
	if len(parser.Errors) > 0 {
		return fmt.Errorf("systemd: syntax error at line %d: %s", parser.Errors[0].Token.StartPos.LineNumber, parser.Errors[0].Text)
	}

	return decodeFileNode(parser.File, rv.Elem())
}

func decodeFileNode(file *FileNode, target reflect.Value) error {
	// Handle map[string]any or any
	if target.Kind() == reflect.Interface {
		m := make(map[string]any)
		if err := decodeFileToMap(file, m); err != nil {
			return err
		}
		target.Set(reflect.ValueOf(m))
		return nil
	}

	if target.Kind() == reflect.Map {
		if target.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("systemd: map key must be string, got %s", target.Type().Key())
		}
		if target.IsNil() {
			target.Set(reflect.MakeMap(target.Type()))
		}
		return decodeFileToMapReflect(file, target)
	}

	if target.Kind() != reflect.Struct {
		return fmt.Errorf("systemd: target must be a struct or map, got %s", target.Kind())
	}

	targetType := target.Type()

	// Map AST sections by clean section name (e.g. "[Container]" -> "Container"),
	// merging assignments from every section that shares a name so that
	// repeated section headers behave the same way real systemd treats
	// them: as if their assignments were concatenated in file order.
	sectionAssignments := make(map[string][]*AssignNode)
	for _, sec := range file.Sections {
		if sec.Text == nil {
			continue
		}
		cleanName := strings.Trim(*sec.Text, "[] \t\r\n")
		sectionAssignments[cleanName] = append(sectionAssignments[cleanName], sec.Assignments...)
	}

	for i := 0; i < target.NumField(); i++ {
		fieldType := targetType.Field(i)
		opts := parseTag(fieldType)

		if opts.ignore || !fieldType.IsExported() {
			continue
		}

		fieldVal := target.Field(i)
		assignments, exists := sectionAssignments[opts.name]
		if !exists {
			continue
		}

		if fieldVal.Kind() == reflect.Pointer {
			if fieldVal.IsNil() {
				fieldVal.Set(reflect.New(fieldVal.Type().Elem()))
			}
			fieldVal = fieldVal.Elem()
		}

		if fieldVal.Kind() != reflect.Struct {
			continue
		}

		if err := decodeSectionNode(assignments, fieldVal); err != nil {
			return fmt.Errorf("section [%s]: %w", opts.name, err)
		}
	}

	return nil
}

// decodeFileToMap builds a dynamic map[string]any representation
func decodeFileToMap(file *FileNode, out map[string]any) error {
	for _, sec := range file.Sections {
		if sec.Text == nil {
			continue
		}
		secName := strings.Trim(*sec.Text, "[] \t\r\n")

		secMap, exists := out[secName].(map[string]any)
		if !exists {
			secMap = make(map[string]any)
			out[secName] = secMap
		}

		for _, assign := range sec.Assignments {
			if assign.Name == nil || assign.Value == nil || assign.Value.Value == nil {
				continue
			}

			key := *assign.Name
			val := *assign.Value.Value

			if existing, found := secMap[key]; found {
				switch v := existing.(type) {
				case []string:
					secMap[key] = append(v, val)
				case string:
					secMap[key] = []string{v, val}
				}
			} else {
				secMap[key] = val
			}
		}
	}
	return nil
}

func decodeFileToMapReflect(file *FileNode, target reflect.Value) error {
	elemType := target.Type().Elem()

	// map[string]any (or any other map[string]interface{}): build the same
	// fully dynamic representation decodeFileToMap already produces.
	if elemType.Kind() == reflect.Interface {
		tempMap := make(map[string]any)
		if err := decodeFileToMap(file, tempMap); err != nil {
			return err
		}
		for k, v := range tempMap {
			target.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(v))
		}
		return nil
	}

	// map[string]<map type>, e.g. map[string]map[string]string or
	// map[string]map[string][]string: decode one inner map per section,
	// merging sections that share a name the same way struct decoding does.
	if elemType.Kind() == reflect.Map {
		if elemType.Key().Kind() != reflect.String {
			return fmt.Errorf("systemd: map key must be string, got %s", elemType.Key())
		}

		for _, sec := range file.Sections {
			if sec.Text == nil {
				continue
			}
			secName := strings.Trim(*sec.Text, "[] \t\r\n")

			innerMap := target.MapIndex(reflect.ValueOf(secName))
			if !innerMap.IsValid() {
				innerMap = reflect.MakeMap(elemType)
			}

			if err := decodeAssignmentsToMap(sec.Assignments, innerMap); err != nil {
				return fmt.Errorf("section [%s]: %w", secName, err)
			}

			target.SetMapIndex(reflect.ValueOf(secName), innerMap)
		}
		return nil
	}

	return fmt.Errorf("systemd: unsupported map value type %s, must be a map or interface{}", elemType)
}

// decodeAssignmentsToMap decodes a flat list of assignments into a reflect
// map value, reusing the same per-value conversion (setFieldValue) that
// struct field decoding uses so both paths agree on type conversion and
// duplicate-key handling.
func decodeAssignmentsToMap(assignments []*AssignNode, target reflect.Value) error {
	elemType := target.Type().Elem()
	isSlice := elemType.Kind() == reflect.Slice
	isInterface := elemType.Kind() == reflect.Interface

	for _, assign := range assignments {
		if assign.Name == nil || assign.Value == nil || assign.Value.Value == nil {
			continue
		}

		key := *assign.Name
		raw := *assign.Value.Value
		keyVal := reflect.ValueOf(key)
		existing := target.MapIndex(keyVal)

		switch {
		case isSlice:
			sliceVal := existing
			if !sliceVal.IsValid() {
				sliceVal = reflect.MakeSlice(elemType, 0, 1)
			}
			itemVal := reflect.New(elemType.Elem()).Elem()
			if err := setFieldValue(itemVal, raw); err != nil {
				return fmt.Errorf("key %s: %w", key, err)
			}
			target.SetMapIndex(keyVal, reflect.Append(sliceVal, itemVal))

		case isInterface:
			if existing.IsValid() {
				actual := existing
				if actual.Kind() == reflect.Interface {
					actual = actual.Elem()
				}
				switch v := actual.Interface().(type) {
				case []string:
					target.SetMapIndex(keyVal, reflect.ValueOf(append(v, raw)))
				case string:
					target.SetMapIndex(keyVal, reflect.ValueOf([]string{v, raw}))
				}
			} else {
				target.SetMapIndex(keyVal, reflect.ValueOf(raw))
			}

		default:
			if existing.IsValid() {
				return fmt.Errorf("duplicate key %q: map value type %s is not a slice", key, elemType)
			}
			itemVal := reflect.New(elemType).Elem()
			if err := setFieldValue(itemVal, raw); err != nil {
				return fmt.Errorf("key %s: %w", key, err)
			}
			target.SetMapIndex(keyVal, itemVal)
		}
	}

	return nil
}

func decodeSectionNode(assignments []*AssignNode, target reflect.Value) error {
	targetType := target.Type()

	// Track non-slice fields that have already received a value
	assignedScalarFields := make(map[string]bool)

	for _, assign := range assignments {
		if assign.Name == nil || assign.Value == nil || assign.Value.Value == nil {
			continue
		}

		assignName := *assign.Name
		rawVal := *assign.Value.Value

		// Find the matching struct field
		fieldIdx := -1
		var matchedOpts structTagOptions

		for i := 0; i < target.NumField(); i++ {
			fieldType := targetType.Field(i)
			opts := parseTag(fieldType)

			if opts.ignore || !fieldType.IsExported() {
				continue
			}

			if strings.EqualFold(opts.name, assignName) {
				fieldIdx = i
				matchedOpts = opts
				break
			}
		}

		// Skip unknown assignments or unexported fields
		if fieldIdx == -1 {
			continue
		}

		fieldVal := target.Field(fieldIdx)

		// Check duplicate assignment for non-slice fields
		if fieldVal.Kind() != reflect.Slice {
			if assignedScalarFields[matchedOpts.name] {
				return fmt.Errorf("duplicate key %q: field %s is not a slice", assignName, targetType.Field(fieldIdx).Name)
			}
			assignedScalarFields[matchedOpts.name] = true
		}

		if err := setFieldValue(fieldVal, rawVal); err != nil {
			return fmt.Errorf("key %s: %w", matchedOpts.name, err)
		}
	}

	return nil
}

func setFieldValue(field reflect.Value, raw string) error {
	if field.CanAddr() {
		if u, ok := field.Addr().Interface().(Unmarshaler); ok {
			return u.UnmarshalSystemd(raw)
		}
	}

	if field.Kind() == reflect.Slice {
		elemType := field.Type().Elem()
		elemVal := reflect.New(elemType).Elem()
		if err := setFieldValue(elemVal, raw); err != nil {
			return err
		}
		field.Set(reflect.Append(field, elemVal))
		return nil
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Bool:
		switch strings.ToLower(raw) {
		case "1", "yes", "true", "on":
			field.SetBool(true)
		case "0", "no", "false", "off":
			field.SetBool(false)
		default:
			b, err := strconv.ParseBool(raw)
			if err != nil {
				return err
			}
			field.SetBool(b)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := parseSystemdDuration(raw)
			if err != nil {
				return err
			}
			field.SetInt(int64(d))
			return nil
		}
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(n)
	default:
		return fmt.Errorf("unsupported field type: %s", field.Type())
	}

	return nil
}
