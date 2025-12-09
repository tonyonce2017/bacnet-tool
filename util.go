package main

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
)

func firstIfSingle(v interface{}) interface{} {
	if v == nil {
		return nil
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice || rv.Kind() != reflect.Array {
		return v
	}

	if rv.Len() != 1 {
		return v
	}

	return rv.Index(0).Interface()
}

func convertValue(value interface{}, valueType string) interface{} {
	switch val := value.(type) {
	case float32:
		switch valueType {
		case "string":
			return fmt.Sprintf("%f", val)
		case "float64":
			if val > math.MaxFloat32 || val < math.SmallestNonzeroFloat32 && val != 0 {
				return val
			}
			return float64(val)
		case "int":
			return int(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case float64:
		switch valueType {
		case "string":
			return fmt.Sprintf("%f", val)
		case "int":
			return int(val)
		case "float32":
			return float32(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case int:
		switch valueType {
		case "string":
			return fmt.Sprintf("%d", val)
		case "float32":
			return float32(val)
		case "float64":
			return float64(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case string:
		switch valueType {
		case "string":
			return fmt.Sprintf("%d", val)
		case "float32":
			if re, err := strconv.ParseFloat(val, 32); err == nil {
				return float32(re)
			}
			return val
		case "float64":
			if re, err := strconv.ParseFloat(val, 64); err == nil {
				return re
			}
			return val
		case "int32":
			if re, err := strconv.ParseInt(val, 10, 32); err == nil {
				return int32(re)
			}
			return val
		case "int64":
			if re, err := strconv.ParseInt(val, 10, 64); err == nil {
				return re
			}
			return val
		case "bool":
			if re, err := strconv.ParseBool(val); err == nil {
				return re
			}
			return val
		default:
			return val
		}
	case bool:
		switch valueType {
		case "string":
			return fmt.Sprintf("%t", val)
		case "float32", "float64", "int32", "int64":
			if val {
				return 1
			} else {
				return 0
			}
		default:
			return val
		}
	default:
		return val
	}
}
