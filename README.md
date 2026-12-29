# Scripting Engine for Backend-as-a-Service

Add-on for [Liberdade's BaaS](https://github.com/liberdade-organizacao/no-backend-api)

## Quickstart

Requirements:
- Go
- Docker (for development)
- BaaS API

From the BaaS API folder, setup the database and run the migrations.

To build and run the scripting engine executable:

``` sh
go build -o main.exe main/main.go
./main.exe up
```

The main execution can configured using the following environment variables:

| Variable name           | Default value                      |
|-------------------------|------------------------------------|
| `SCRIPTING_ENGINE_PORT` | ":7781"                            |
| `DATABASE_FILE`         | "./db/database.sqlite"             |
| `DATABASE_FOLDER`       | "./db/fs"                          |
| `SALT`                  | "supersecretkeyyoushouldnotcommit" |

### Compilation Notes

It might be required to compile this project for different architectures.
In this case, cross-compilation should be available from Go's compiler:

``` sh
env GOOS=target-OS GOARCH=target-architecture go build package-import-path
```

For example:

``` sh
env GOOS=linux GOARCH=arm go build -o main.exe main/main.go
```

## JSON files in Lua actions

Use `from_json` to parse UTF-8 file contents and `to_json` to serialize a Lua value.
For example, this action updates a counter in an existing user file.

```lua
function main(filename)
  local doc = assert(from_json(download_user_file(filename)))
  doc.count = doc.count + 1
  local contents = assert(to_json(doc))
  return upload_user_file(filename, contents) or "ok"
end
```

Both helpers return `nil, error_message` on failure. Check the error when
decoding a top-level boolean, since `false` is a valid result.

* JSON objects use string keys. Arrays use consecutive integer keys starting
  at 1. An empty Lua table encodes as `{}`. Use `from_json("[]")` for an empty array.
* Use `json_null` for JSON null, including inside arrays and objects.
* Numbers use Lua's floating-point precision. Values with magnitude above
  9007199254740991 are rejected. Store large identifiers as strings.

## Development

To run unit tests:

``` sh
make test
```


