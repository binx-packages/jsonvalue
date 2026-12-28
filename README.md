# jsonvalue

JSON of any shape, for [BinX](https://binx-lang.org): read it into a tree, walk it, change it, write it back.

BinX's own `json` module reads JSON into a type you declare (`let u: User? = json.decode(text)`), which is the right tool when you know the shape. jsonvalue is for the rest: webhooks whose keys change from one event to the next, configuration files, provider profiles, JSON Schema documents, template data. The `template` and `jsonschema` packages are built on it.

```binx
import jsonvalue

fn main() -> ! {
  let order = jsonvalue.parse('{"id": 1042, "city": "Montréal", "lines": [{"item": "latte", "cents": 525}]}')
  print((order.get("city") ?? jsonvalue.Null).as_string() ?? "")         // Montréal
  print((order.path("lines[0].cents") ?? jsonvalue.Null).as_int() ?? 0)  // 525
  print(order.with("city", jsonvalue.string("Laval")).encode())
}
```

- **Strict RFC 8259 reader.** All 95 `y_` cases of [JSONTestSuite](https://github.com/nst/JSONTestSuite) are accepted and all 188 `n_` cases refused; the 35 `i_` cases are listed [below](#implementation-defined-cases). Failures are `Invalid` with the line and the column.
- **Nothing lost.** Numbers keep the exact text they were written with (`19.90`, a 30-digit id, `1e400`), and objects keep their keys in order.
- **Safe on hostile input.** Limits on depth, total size, string size and items, a policy for duplicate keys, lone surrogates and bytes that aren't UTF-8.
- **Paths**: `get`, `at`, RFC 6901 JSON Pointer, and dotted paths as templates write them (`order.lines[0].cents`).
- **Equality as JSON Schema defines it** (`1 == 1.0`, objects in any key order) and exact number comparison of any size.

## Installing

```sh
binx add github.com/binx-packages/jsonvalue
```

## Contents

- [The value](#the-value)
- [Reading JSON](#reading-json)
- [Reading a value as BinX](#reading-a-value-as-binx)
- [Arrays, objects and paths](#arrays-objects-and-paths)
- [Making and changing values](#making-and-changing-values)
- [Numbers](#numbers)
- [Writing JSON](#writing-json)
- [Equality](#equality)
- [An example, run](#an-example-run)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Speed](#speed)
- [Implementation-defined cases](#implementation-defined-cases)
- [Limits](#limits)

## The value

```binx
enum Value {
  Null
  Bool(on: Bool)
  Number(text: String)
  Str(s: String)
  Arr(list: List[Value])
  Obj(fields: Fields)
}
```

Match on it like any enum (the case names need no module prefix in patterns):

```binx
match order.get("gst") ?? jsonvalue.Null {
  Number(t) -> print("gst as written: {t}")      // gst as written: 0.63
  _ -> print("no gst")
}
```

`Fields` holds an object's members in order: `names: List[String]`, `vals: List[Value]`, and from 17 keys on a `Map` index so lookups stay constant. Its methods:

| `Fields` method | Gives |
|---|---|
| `len()` | How many members |
| `find(key) -> Int` | Where `key` is, or -1 |
| `get(key) -> Value?` | The member's value |
| `name(i)`, `value(i)` | The key and the value at position `i` |
| `set(key, v) -> Fields` | A copy with `key` replaced where it is, or added at the end |
| `without(key) -> Fields` | A copy without `key` |

BinX has no optional chaining, so a missing member is read with a default: `(order.get("city") ?? jsonvalue.Null).as_string() ?? ""`.

## Reading JSON

| Function | Gives |
|---|---|
| `jsonvalue.parse(text) -> Value!` | The value, by the default options |
| `jsonvalue.parse_with(text, options) -> Value!` | The same, with `Options` |
| `jsonvalue.parse_bytes(data, options) -> Value!` | From `Bytes` (a file, a request body) |
| `jsonvalue.valid(text) -> Bool` | Whether `text` is one JSON value (Go's `json.Valid`) |
| `jsonvalue.from(value: Json) -> Value` | Any BinX value (Int, Float, Decimal, Bool, String, lists, maps, optionals, your own types) as a tree, the way `json.encode` writes it |

A failure is `Invalid` whose message starts with the place, and whose fields hold it: `"line"` and `"column"` (from 1; the column counts characters, not bytes) and `"offset"` (bytes from 0).

```binx
let broken = jsonvalue.parse("\{\"city\": \"Laval\",\n \"people\": 438366,\n\}") catch e {
  print(e.message)          // line 3, column 1: a comma before '}': JSON has no trailing commas
  jsonvalue.Null
}
```

Other messages say what was expected and what was found: `expected ',' or ']' after an array item, found '2'`, `the text ends inside the object opened at line 1, column 1`, `a number can't have a leading zero`, `a tab must be escaped inside a string`, `\x isn't a JSON escape: ...`, `byte 0xE9 isn't UTF-8: JSON text must be UTF-8`, `nesting deeper than 512 levels`.

| `Options` setting | Default | Meaning |
|---|---|---|
| `duplicates` | `"last"` | A key written twice in one object: `"last"` keeps the last value at the first one's place (as JavaScript, Go and serde_json do), `"first"` keeps the first, `"error"` refuses the text |
| `max_depth` | `512` | Arrays and objects inside each other at most this deep |
| `max_size` | `67108864` (64 MB) | The whole text at most this many bytes; `0`: no limit |
| `max_string` | `0` | One string at most this many bytes once read; `0`: no limit |
| `max_items` | `0` | One array or object at most this many items; `0`: no limit |
| `lone_surrogates` | `"replace"` | `\uD800` without its pair: `"replace"` writes U+FFFD (Go, JavaScript); `"error"` refuses the text (serde_json) |
| `invalid_utf8` | `"error"` | Bytes that aren't UTF-8: `"error"` refuses the text (RFC 8259 requires UTF-8); `"replace"` writes one U+FFFD per bad run |
| `allow_bom` | `false` | Accept a UTF-8 byte order mark at the start |

```binx
let strict = jsonvalue.Options(duplicates: "error", max_depth: 32, max_size: 1_048_576)
let profile = jsonvalue.parse_with(text, strict)
```

## Reading a value as BinX

| `Value` method | Gives |
|---|---|
| `kind()` | `"null"`, `"boolean"`, `"number"`, `"string"`, `"array"` or `"object"` (JSON Schema's names) |
| `is_null()`, `is_bool()`, `is_number()`, `is_string()`, `is_array()`, `is_object()` | Whether it's that kind |
| `is_integer()` | A number with no fraction: `3`, `1.0` and `1e2` are; `1.5` isn't |
| `as_bool() -> Bool?` | |
| `as_string() -> String?` | |
| `as_int() -> Int?` | A whole number that fits (`1e2` gives 100); none for `1.5` or past 64 bits |
| `as_float() -> Float?` | The nearest Float; none past its range |
| `as_decimal() -> Decimal?` | Exactly, as a [Decimal](https://binx-lang.org/docs/language#decimal); none past 38 digits |
| `number_text() -> String?` | The number as written: `"19.90"`, `"1e3"` |
| `as_array() -> List[Value]?` | |
| `as_object() -> Fields?` | |

Each gives `none` when the value is another kind.

```binx
let qst = order.get("qst") ?? jsonvalue.Null
print("{qst.as_decimal() ?? 0}  {qst.as_float() ?? 0.0}  {qst.is_integer()}")   // 1.25  1.25  false
```

## Arrays, objects and paths

| `Value` method | Gives |
|---|---|
| `len()` | An array's items or an object's members; 0 otherwise |
| `keys() -> List[String]` | An object's keys in order |
| `items() -> List[Value]` | An array's items, or an object's values, in order |
| `get(key) -> Value?` | An object's member |
| `has(key) -> Bool` | Whether an object has the key |
| `at(i) -> Value?` | An array's item from 0; `-1` is the last |
| `pointer(ptr) -> Value?` | What an [RFC 6901](https://www.rfc-editor.org/rfc/rfc6901) JSON Pointer names: `""` is the whole value, `"/lines/0/cents"`, `~1` for `/` and `~0` for `~` in keys. Indexes are digits with no leading zero |
| `path(p) -> Value?` | A dotted path: `order.city`, `lines[0].cents`, `lines.0.cents`, `lines[-1]`, `["a key.with dots"]` or `['...']`, an optional leading `$` |

| Function | Gives |
|---|---|
| `jsonvalue.pointer_parts(ptr) -> List[String]?` | A pointer's tokens, unescaped: `"/a~1b/0"` gives `["a/b", "0"]`; none if it isn't a pointer |
| `jsonvalue.pointer_of(tokens) -> String` | The pointer for tokens: `["a/b", "0"]` gives `"/a~1b/0"` |
| `jsonvalue.escape_pointer(key) -> String` | One key as a token |

```binx
print((order.path("lines[1].item") ?? jsonvalue.Null).as_string() ?? "")   // croissant
print((order.pointer("/lines/0/cents") ?? jsonvalue.Null).as_int() ?? 0)    // 525
print(order.keys().join(", "))      // id, city, zone, paid, lines, gst, qst
for line in (order.get("lines") ?? jsonvalue.Null).items() {
  print("{(line.get("item") ?? jsonvalue.Null).as_string() ?? ""}: {(line.get("cents") ?? jsonvalue.Null).as_int() ?? 0}")
}
// latte: 525
// croissant: 725
```

## Making and changing values

Values are values: changing one gives a changed copy, and the original stays as it was (BinX shares the unchanged parts).

| Function | Gives |
|---|---|
| `jsonvalue.Null` | null |
| `jsonvalue.bool(b)`, `jsonvalue.string(s)`, `jsonvalue.int(n)`, `jsonvalue.decimal(d)` | |
| `jsonvalue.float(x)` | A number; NaN and the infinities have no JSON form and become null, as in JavaScript and BinX's `json.encode` |
| `jsonvalue.number(text) -> Value!` | A number from its JSON text; Invalid when it isn't one |
| `jsonvalue.array(items)`, `jsonvalue.strings(list_of_strings)` | Arrays |
| `jsonvalue.empty_object()` | `{}` |
| `jsonvalue.object() -> ObjectBuilder` | `.value(key, v)`, `.string`, `.int`, `.float`, `.decimal`, `.bool`, then `.done()`. A key given twice keeps its place with the last value |
| `jsonvalue.list() -> ArrayBuilder` | `.value(v)`, `.string`, `.int`, `.float`, `.decimal`, `.bool`, then `.done()` |

| `Value` method | Gives |
|---|---|
| `with(key, v) -> Value` | An object with `key` set (replaced where it is, or added at the end); anything else becomes an object first |
| `without(key) -> Value` | An object without `key` |
| `push(v) -> Value` | An array with `v` at the end; anything else becomes an array first |
| `set_pointer(ptr, v) -> Value!` | The value at a JSON Pointer set. The parent must exist: an object's key is added or replaced, an array's index replaced, and `-` adds at the end (RFC 6902's `add`). NotFound when the parent is missing, Invalid for a malformed pointer |

```binx
let laval = jsonvalue.object()
  .string("city", "Laval")
  .int("people", 438366)
  .value("tags", jsonvalue.strings(["île Jésus", "rive nord"]))
  .done()
print(laval.encode())   // {"city":"Laval","people":438366,"tags":["île Jésus","rive nord"]}

let moved = order.with("city", jsonvalue.string("Longueuil")).without("paid")
print(moved.set_pointer("/lines/-", jsonvalue.object().string("item", "bagel").int("cents", 350).done()).encode())
// {"id":1042,"city":"Longueuil","zone":"America/Montreal","lines":[{"item":"latte","cents":525},{"item":"croissant","cents":725},{"item":"bagel","cents":350}],"gst":0.63,"qst":1.25}
```

Any BinX value becomes a tree with `from`, which takes a `Json` parameter (the value's JSON text):

```binx
let typed = Order(id: 7, city: "Québec", lines: [Line("chocolatine", 375)])
print(jsonvalue.from(typed).pretty())
```

The other way, a tree into your own type, is BinX's own decoder: `let o: Order? = json.decode(tree.encode())`.

## Numbers

A number keeps its text, so nothing is rounded until you ask for an Int, a Float or a Decimal. For comparing and for exact arithmetic on numbers of any size:

| Function | Gives |
|---|---|
| `jsonvalue.compare_numbers(a, b) -> Int` | -1, 0 or 1, exactly, for two JSON number texts of any size or form: `"1.0"` equals `"1"`, `"1e400"` is larger than `"99"` |
| `jsonvalue.number_parts(text) -> Parts` | `negative`, `digits` (significant digits, no leading or trailing zeros; `""` for zero) and `exponent`: `"-12.50e2"` is `-125 × 10^1`. For exact arithmetic such as JSON Schema's `multipleOf` |

## Writing JSON

| Function | Gives |
|---|---|
| `v.encode()`, `jsonvalue.encode(v)` | Compact text |
| `v.pretty()`, `jsonvalue.pretty(v)` | Two spaces per level, one member per line |
| `jsonvalue.encode_with(v, options)` | As `EncodeOptions` say |
| `jsonvalue.quote(s, options) -> String` | One string in quotes, escaped |
| `jsonvalue.before(a, b) -> Bool` | Whether `a` sorts before `b`, byte by byte (the order `sort_keys` uses) |

| `EncodeOptions` setting | Default | Meaning |
|---|---|---|
| `indent` | `""` | Indentation per level (`"  "`, `"\t"`); `""` writes one line |
| `newline` | `"\n"` | Between lines when indenting |
| `sort_keys` | `false` | Keys in byte order instead of their own (stable output, as Go writes maps) |
| `escape_html` | `false` | `<`, `>`, `&`, U+2028 and U+2029 as `\u` escapes, for text inside `<script>` (Go's default) |
| `ascii` | `false` | Every character past ASCII as `\uXXXX` (surrogate pairs past U+FFFF) |
| `escape_slash` | `false` | `/` as `\/` |

Only `"`, `\` and control characters are escaped by default; control characters use the short escapes (`\n`, `\t`, `\b`, ...) or `\u00XX`.

```binx
let options = jsonvalue.EncodeOptions(sort_keys: true, ascii: true, escape_html: true)
print(jsonvalue.encode_with(jsonvalue.parse('{"zone": "<est>", "city": "Montréal"}'), options))
// {"city":"Montr\u00e9al","zone":"\u003cest\u003e"}
```

## Equality

`jsonvalue.equal(a, b)` and `a.equals(b)` compare as [JSON Schema](https://json-schema.org/draft/2020-12/json-schema-core#section-4.2.2) does: numbers by value (`1` equals `1.0`), arrays item by item, objects by their keys and values in any order.

```binx
print(jsonvalue.equal(jsonvalue.parse('[1, {"a": 2.0}]'), jsonvalue.parse('[1.0, {"a": 2}]')))   // true
```

## An example, run

`examples/montreal.bx` holds every example above; `cd examples && binx run montreal.bx` prints:

```
Montréal
croissant
525
id, city, zone, paid, lines, gst, qst
latte: 525
croissant: 725
gst as written: 0.63
1.25  1.25  false
true
1
line 3, column 1: a comma before '}': JSON has no trailing commas
null
{"city":"Laval","people":438366,"tags":["île Jésus","rive nord"]}
{"id":1042,"city":"Longueuil","zone":"America/Montreal","lines":[{"item":"latte","cents":525},{"item":"croissant","cents":725},{"item":"bagel","cents":350}],"gst":0.63,"qst":1.25}
{
  "id": 7,
  "city": "Québec",
  "lines": [
    {
      "item": "chocolatine",
      "cents": 375
    }
  ]
}
{"city":"Montr\u00e9al","zone":"\u003cest\u003e"}
```

## Compared with Go and Rust

Go's `encoding/json` decodes unknown JSON into `any` (`map[string]any`, `[]any`, `float64` or `json.Number`); Rust's `serde_json::Value` is the closest equivalent of this package.

| | jsonvalue | Go `encoding/json` + `any` | Rust `serde_json::Value` |
|---|---|---|---|
| Strict RFC 8259 reader, JSONTestSuite y/n all right | ✓ | ✓ | ✓ |
| Error with line and column | ✓ (column in characters) | byte offset only | ✓ |
| Keys kept in order | ✓ | – (maps) | with `preserve_order` |
| Numbers kept exactly, any size | ✓ | with `UseNumber` | with `arbitrary_precision` |
| Int / Float / Decimal accessors | ✓ | `Int64`, `Float64` | `as_i64`, `as_u64`, `as_f64` |
| Duplicate-key policy | last, first or error | last | last (error with a custom visitor) |
| Depth limit | ✓, setting | 10 000, fixed | 128, fixed (or `unbounded_depth`) |
| Size, string and item limits | ✓ | – | – |
| Lone surrogates | replace or error | replace | error |
| Invalid UTF-8 | error or replace | replace | error |
| JSON Pointer read | ✓ | – | `pointer` |
| JSON Pointer write | `set_pointer` (copy) | – | `pointer_mut` (in place) |
| Dotted paths | ✓ | – | – |
| Builders | ✓ | map literals | `json!` macro |
| Any typed value to a tree | `from` | `Marshal` then `Unmarshal` | `to_value` |
| Tree to a typed value | `json.decode(v.encode())` | `Unmarshal` again | `from_value` |
| Compact and indented output | ✓ | ✓ | ✓ |
| Sorted keys | option | always (maps) | default without `preserve_order` |
| HTML-safe and ASCII-only output | options | HTML on by default | – |
| JSON Schema equality (1 == 1.0) | ✓ | – | – (`1 != 1.0`) |
| Exact number comparison of any size | ✓ | – | – |
| `Valid` without building a tree | builds one | ✓ | – |
| Streaming token reader, several values in one stream | – | `Decoder.Token`, `More` | `StreamDeserializer` |
| Raw, undecoded parts (`RawMessage`, `RawValue`) | – | ✓ | ✓ |
| Changing in place | – (changed copies) | ✓ | ✓ (`get_mut`, `IndexMut`) |

Missing, as the table shows: a streaming token reader for many values in one stream (BinX's `json` module and `fs` line reading cover NDJSON today), raw undecoded parts, and changing a tree in place (BinX values are copied; the copies share their unchanged parts).

## Speed

The same work in BinX and in Go 1.25's `encoding/json` (into `any`, with `UseNumber` so numbers keep their text as here), on the same input: `bench/orders.json`, 177 KB of made-up café orders with French text (`bench/make_input.py` writes it). Each benchmark reads the file first, in both languages. `binx bench` runs `bench/jsonvalue_bench.bx`; `cd bench/go && go test -bench .` runs the Go side. Apple M1, shared with other builds at the time, so each number is the best of several runs.

| Benchmark | BinX | BinX `--unchecked` | Go `encoding/json` |
|---|---|---|---|
| read the file only | 0.02 ms | 0.03 ms | 0.03 ms |
| parse | 2.34 ms | 2.34 ms | 1.79 ms |
| parse, then encode compact | 4.12 ms | 4.02 ms | 2.89 ms |
| parse, then encode indented | 4.49 ms | 4.43 ms | 3.61 ms |
| parse, then read 800 numbers through keys and pointers | 2.65 ms | 2.63 ms | 1.79 ms |
| parse twice, then compare the trees | 5.32 ms | 5.30 ms | 6.48 ms (`reflect.DeepEqual`) |

"BinX" is the default build; "BinX `--unchecked`" turns off overflow and index checks for the whole build (`binx bench --unchecked`), which changes little here: the time goes into allocating the tree, not arithmetic. Reading takes about 1.3 times Go's time and writing about 1.4 times; comparing trees is faster than Go's `DeepEqual`, while comparing numbers by value, which `DeepEqual` doesn't. jsonvalue also keeps key order and checks UTF-8 in strings, which Go's maps and decoder don't.

## Implementation-defined cases

JSONTestSuite's `i_` cases may be accepted or refused. With the default options:

- **Accepted**: huge and tiny numbers (`1e+9999`, `123e-10000000`, 30-digit integers): they keep their text, `as_float` gives none past Float's range and `as_int` none past 64 bits; lone and inverted surrogates in `\u` escapes (U+FFFD; `lone_surrogates: "error"` refuses them); 500 nested arrays.
- **Refused**: bytes that aren't UTF-8 (invalid, overlong, truncated, surrogates encoded in UTF-8, past U+10FFFF, Latin-1, UTF-16 with or without a byte order mark; `invalid_utf8: "replace"` accepts them with U+FFFD); a UTF-8 byte order mark (`allow_bom: true` accepts it).

`tests/suite_test.bx` runs every case of the suite.

## Limits

- Strings are BinX Strings: a `\u0000` escape reads as a NUL character inside the string, as in Go and Rust.
- The reader is recursive; depth is limited by `max_depth` (512), so hostile nesting is refused before it can use up the stack.
- Changing a value gives a changed copy; there are no references into a tree.

## License

Apache-2.0: see [LICENSE](LICENSE). The JSONTestSuite files in `tests/data/` are MIT: see [NOTICE](NOTICE).
