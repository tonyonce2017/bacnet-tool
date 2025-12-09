package main

import "reflect"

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
