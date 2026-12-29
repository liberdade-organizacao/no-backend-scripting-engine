package common

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestLuaJSONEdit(t *testing.T) {
	script := `
function main(contents)
  local doc = assert(from_json(contents))
  assert(doc.items[1].active == false)
  assert(doc.items[2] == json_null)
  doc.items[1].count = doc.items[1].count + 1
  doc.items[3] = {name = "new", active = true}
  return assert(to_json(doc))
end`
	input := `{"items":[{"count":2,"active":false},null],"title":"雪\n\"hi\"","extra":null}`
	want := `{"items":[{"count":3,"active":false},null,{"name":"new","active":true}],"title":"雪\n\"hi\"","extra":null}`

	got, err := RunLuaAction(0, 0, script, input, nil)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal([]byte(got), &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLuaJSONRoundTrip(t *testing.T) {
	const script = `function main(input) return to_json(from_json(input)) end`
	for _, input := range []string{`[]`, `{}`, `[null,[],{},false]`, `"hello"`, "false", "-2.5", "null", "9007199254740991", `{"id":"9007199254740993"}`} {
		got, err := RunLuaAction(0, 0, script, input, nil)
		if err != nil || got != input {
			t.Errorf("round trip of %s returned %q, %v", input, got, err)
		}
	}
}

func TestLuaJSONTables(t *testing.T) {
	script := `
function main()
  local shared = {value = "ok"}
  local cleared = from_json("[1]")
  cleared[1] = nil
  return to_json({shared, shared, {}, cleared, json_null})
end`
	got, err := RunLuaAction(0, 0, script, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"value":"ok"},{"value":"ok"},{},[],null]`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLuaJSONErrors(t *testing.T) {
	script := `
function main()
  local function check(value, err)
    assert(value == nil and type(err) == "string" and #err > 0)
  end
  check(from_json("{"))
  check(from_json("true false"))
  check(from_json(nil))
  check(to_json(from_json("{")))
  local bad = string.char(255)
  check(from_json('"' .. bad .. '"'))
  check(to_json(bad))
  check(to_json({[bad] = true}))
  check(from_json('{"ids":[9007199254740993]}'))
  check(to_json({id = -9007199254740993}))
  check(to_json({[2] = "sparse"}))
  check(to_json({1, name = "mixed"}))
  check(to_json({[false] = "invalid key"}))
  check(to_json(main))
  check(to_json({main}))
  check(to_json(math.sqrt(-1)))
  local cycle = {}
  cycle.self = cycle
  check(to_json(cycle))
  return to_json({ok = true})
end`
	got, err := RunLuaAction(0, 0, script, "", nil)
	if err != nil || got != `{"ok":true}` {
		t.Fatalf("after invalid JSON inputs got %q, %v", got, err)
	}
}
