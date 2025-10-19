package redis

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strconv"

	jsoniter "github.com/json-iterator/go"
)

// 변환
func toMapStringInterface(val interface{}) (map[string]interface{}, error) {
	if m, ok := val.(map[string]interface{}); ok {
		return m, nil
	}

	// reflection 확인
	rv := reflect.ValueOf(val)
	if rv.Kind() == reflect.Map {
		result := make(map[string]interface{})
		for _, key := range rv.MapKeys() {
			// key 가 string 인경우만 허용
			if k, ok := key.Interface().(string); ok {
				result[k] = rv.MapIndex(key).Interface()
			} else {
				return nil, errors.New("map key is not a string")
			}
		}
		return result, nil
	}
	log.Printf("convert error: (value=%v)", val)
	return nil, errors.New("value cannot be converted to map interface ")
}

// 복합타입(map/slice/struct/ptr)은 JSON, 스칼라는 문자열
func toRedisString(v interface{}) (string, error) {
	if v == nil {
		return "", nil
	}
	switch t := v.(type) {
	case string:
		return t, nil
	case json.RawMessage:
		return string(t), nil
	case []byte:
		return string(t), nil
	case bool:
		return strconv.FormatBool(t), nil
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", t), nil
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", t), nil
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), nil
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		b, err := jsoniter.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(b), nil
	case reflect.Pointer:
		if rv.IsNil() {
			return "", nil
		}
		return toRedisString(rv.Elem().Interface())
	default:
		// 마지막 안전망: JSON 시도 → 실패 시 fmt
		if b, err := jsoniter.Marshal(v); err == nil {
			return string(b), nil
		}
		return fmt.Sprintf("%v", v), nil
	}
}
