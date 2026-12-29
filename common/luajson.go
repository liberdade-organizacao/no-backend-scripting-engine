package common

import (
	"encoding/json"
	"fmt"
	"math"
	"unicode/utf8"

	lua "github.com/yuin/gopher-lua"
)

// Lua numbers are float64. Beyond this range adjacent integer IDs can collapse.
const maxSafeInteger = 1<<53 - 1

// Keep the null value and array marker local to each action's Lua state.
type luaJSON struct {
	null    *lua.LUserData
	arrayMT *lua.LTable
}

func registerJSON(L *lua.LState) {
	j := luaJSON{null: L.NewUserData(), arrayMT: L.NewTable()}
	L.SetGlobal("json_null", j.null)
	L.SetGlobal("from_json", L.NewFunction(j.decode))
	L.SetGlobal("to_json", L.NewFunction(j.encode))
}

func jsonError(L *lua.LState, err error) int {
	L.Push(lua.LNil)
	L.Push(lua.LString(err.Error()))
	return 2
}

func (j luaJSON) decode(L *lua.LState) int {
	input, ok := L.Get(1).(lua.LString)
	if !ok || !utf8.ValidString(string(input)) {
		return jsonError(L, fmt.Errorf("expected UTF-8 JSON text"))
	}
	var value any
	if err := json.Unmarshal([]byte(input), &value); err != nil {
		return jsonError(L, err)
	}
	out, err := j.toLua(L, value)
	if err != nil {
		return jsonError(L, err)
	}
	L.Push(out)
	return 1
}

func (j luaJSON) toLua(L *lua.LState, value any) (lua.LValue, error) {
	switch v := value.(type) {
	case bool:
		return lua.LBool(v), nil
	case float64:
		if math.Abs(v) > maxSafeInteger {
			return nil, fmt.Errorf("JSON number outside Lua's safe integer range")
		}
		return lua.LNumber(v), nil
	case string:
		return lua.LString(v), nil
	case []any:
		t := L.CreateTable(len(v), 0)
		// Remember the array shape even if the last element is removed.
		L.SetMetatable(t, j.arrayMT)
		for i, item := range v {
			child, err := j.toLua(L, item)
			if err != nil {
				return nil, err
			}
			t.RawSetInt(i+1, child)
		}
		return t, nil
	case map[string]any:
		t := L.CreateTable(0, len(v))
		for key, item := range v {
			child, err := j.toLua(L, item)
			if err != nil {
				return nil, err
			}
			t.RawSetString(key, child)
		}
		return t, nil
	default:
		// A Lua nil would delete the key or leave a hole in an array.
		return j.null, nil
	}
}

func (j luaJSON) encode(L *lua.LState) int {
	value, err := j.fromLua(L.Get(1), make(map[*lua.LTable]bool))
	if err != nil {
		return jsonError(L, err)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return jsonError(L, err)
	}
	L.Push(lua.LString(data))
	return 1
}

func (j luaJSON) fromLua(value lua.LValue, parents map[*lua.LTable]bool) (any, error) {
	if value == j.null {
		return nil, nil
	}
	switch v := value.(type) {
	case lua.LBool:
		return bool(v), nil
	case lua.LNumber:
		if math.Abs(float64(v)) > maxSafeInteger {
			return nil, fmt.Errorf("JSON number outside Lua's safe integer range")
		}
		return float64(v), nil
	case lua.LString:
		if !utf8.ValidString(string(v)) {
			return nil, fmt.Errorf("JSON strings must be valid UTF-8")
		}
		return string(v), nil
	case *lua.LTable:
		if parents[v] {
			return nil, fmt.Errorf("cannot encode a cyclic table as JSON")
		}
		parents[v] = true
		defer delete(parents, v)
		return j.table(v, parents)
	default:
		return nil, fmt.Errorf("cannot encode %s as JSON", value.Type())
	}
}

func (j luaJSON) table(t *lua.LTable, parents map[*lua.LTable]bool) (any, error) {
	n := t.Len()
	if n > 0 || t.Metatable == j.arrayMT {
		items := make([]any, 0, n)
		for k, v := t.Next(lua.LNil); k != lua.LNil; k, v = t.Next(k) {
			if k != lua.LNumber(len(items)+1) {
				return nil, fmt.Errorf("JSON arrays require consecutive integer keys starting at 1")
			}
			item, err := j.fromLua(v, parents)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	}

	object := make(map[string]any)
	for k, v := t.Next(lua.LNil); k != lua.LNil; k, v = t.Next(k) {
		key, ok := k.(lua.LString)
		if !ok || !utf8.ValidString(string(key)) {
			return nil, fmt.Errorf("JSON objects require UTF-8 string keys")
		}
		item, err := j.fromLua(v, parents)
		if err != nil {
			return nil, err
		}
		object[string(key)] = item
	}
	return object, nil
}
