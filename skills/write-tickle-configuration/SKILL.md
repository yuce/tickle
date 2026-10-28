---
name: write-tickle-configuration
description: Write valid Tickle configuration files. Use this skill when creating or editing Tickle (.tickle / .tkl) configuration, including key-value pairs, maps, lists, numbers with suffixes, strings (quoted, pipe, raw blocks), placeholders, default placeholder values, and format strings.
---

# Writing Tickle Configuration

Tickle is a concise configuration language. This skill describes the complete syntax so you can produce valid `.tickle` / `.tkl` files.

## Top-level structure

- The top level (and maps) consist of key-value pairs separated by a colon (`:`).
- Pairs may optionally be separated by a single comma (`,`). Commas are optional; do not add them unless needed.
- A **key** must be a double-quoted string, *unless* it consists only of letters, digits, and underscore — in which case it can be written without quotes.
- It is an **error to specify the same key more than once**.

```
key1: "VALUE1"
key2: 10
"key 3": true
"key 5": {
    key_a: 3.14
}
key_6: [
    "item1"
    true
    "item3"
    4
    | some string value
]
```

### Nested maps via dot notation

Nested map values can be written with dot-separated keys. This is equivalent to nested maps:

```
key1.key2.key3: "nested value"
```
is equivalent to:
```
key1: {
    key2: {
        key3: "nested value"
    }
}
```

If the specified keys already exist, the corresponding values are **updated**, not overwritten.

## Data types

Supported types: signed/unsigned 64-bit integers, doubles (floating point), strings, booleans, and their lists and maps.

### Numbers

- Integers are **signed by default** when they start with `+`, `-`, or no sign — unless they have a suffix.
- A number containing a dot (`.`) is a **floating point** number.

Unsigned integer prefixes:
* `0x` — hexadecimal unsigned integer
* `0o` — octal unsigned integer
* `0d` — decimal unsigned integer

Byte-size suffixes (result is an unsigned integer):
* `kb`, `mb`, `gb`, `tb`, `pb`, `eb` — multiply the value by `1<<10`, `1<<20`, `1<<30`, `1<<40`, `1<<50`, `1<<60` respectively.

Time-duration suffixes (result is an unsigned integer representing a duration):
* `ns`, `us`, `ms`, `s`, `m`, `h` — multiply the value by `1`, `1000`, `1000000`, `1000000000`, `60000000000`, `3600000000000` respectively.

Examples: `42`, `-7`, `+3`, `3.14`, `0x1F`, `0o17`, `0d10`, `10gb`, `10h`.

### Strings

- Single or double quotes produce a string. Escape the quote character with a backslash (`\"` or `\'`).
- A quoted string **cannot span more than one line**.

Pipe strings (single line, trimmed):
A line that is not inside a raw string block and starts with `|` is a string spanning to the end of the line. The value is trimmed.

```
build: [
    | rm -f hello  # Make sure hello is created anew
    | cc -o hello hello.c
    | echo "Done!"
]
```
Equivalent to:
```
build: [
    "rm -f hello  # Make sure hello is created anew",
    "cc -o hello hello.c",
    "echo \"Done!\"",
]
```

Raw / indented string blocks:
Enclose with a line that ends with `~~~` and a closing line that ends with `~~~`. The block's indentation is determined by the number of leading spaces on the first content line. Unclosed raw string blocks are invalid.

```
my_indented_string:
    ~~~
    This is line 1.
    This is line 2.
        This is line 3.
            This is line 4.
    This is line 5.
    ~~~
```

Line continuation in raw blocks:
If a line inside a raw string block ends with a backslash (`\`), the newline is removed and the line merges with the next line. (A literal trailing backslash is written as `\\`.)

### Booleans

- `true` → true boolean value.
- `false` → false boolean value.

### Maps

A map starts with `{` and ends with `}`. It contains key-value pairs separated by colon (`:`), optionally separated by a single comma (`,`). A map may contain nested maps and lists. Keys follow the same quoting rules as top-level keys.

### Lists

A list starts with `[` and ends with `]`. It contains values, optionally separated by a single comma (`,`). A list may contain nested lists and any other value.

## Placeholders

A placeholder holds a value not known at write time; it is substituted during parsing.

- Syntax: one or more alphanumeric characters, underscores (`_`), or colons (`:`), enclosed between `$(` and `)`.
  * `$(API_KEY)` → placeholder named `API_KEY`
  * `$(E:USER)` → placeholder named `E:USER`
  * `$(port_123)` → placeholder named `port_123`

Placeholders are written where a value is expected. The resulting type depends on the substituted value (string, integer, boolean, etc.).

```
web_api_key: $(E:SAMPLE_API_KEY)  # evaluates to a string
max_tokens: $(MAX_TOKENS)         # evaluates to an integer
enabled: $(API:enabled)           # evaluates to a boolean
```

**Missing placeholders are not an error**: the corresponding entry or list item is removed.

```
a: "some-value"
b: $(MISSING)
c: {
    c1: $(MISSING)
    c2: "OK"
}
d: [ 1 $(MISSING) 3]
```
Equivalent to:
```
a: "some-value"
c: {
    c2: "OK"
}
d: [ 1 3]
```

### Default placeholder values

Define a default inside the file using `=`:

```
PLACEHOLDER = VALUE
```

- A default placeholder name must consist only of letters, numbers, and underscore (`_`). Colons (`:`) and dots (`.`) are **not allowed**.
- The value can be any supported data type.
- It is an error to define the same placeholder more than once.
- If a placeholder has a default in the file, that default is used when no external value is provided.

```
source = "www"

component: {
    data_source: $(source)
}
```

## Format strings

A format string mixes literal text and placeholders, rendered to its final form after all placeholders are resolved. Prepend `f` to the string:

- Double-quoted: `f"Greetings $(name)"`
- Single-quoted: `f'Total Price is $(price) TL'`
- Pipe-style (single line): `f| api_$(key)`
- Multiline: a raw string block whose opening line starts with `f~~~` instead of `~~~`.

```
greeting: f"Greetings $(name)"
price_message: f'Total Price is $(price) TL'
api_header: f| api_$(key)
welcome: f~~~
    Dear $(name) $(surname),

    Welcome to our site $(site_name).
~~~
```

If **any** placeholder within a format string is missing (no value and no default), the entire entry or list item containing that format string is removed.

## Comments

- A line starting with `#` is a comment line.
- You may also add a comment on the same line after a value.

```
key1: "value"   # inline comment
# full-line comment
```

## Writing checklist

1. Keys are unique; quote keys only when they contain characters other than letters/digits/underscore.
2. Use `:` between key and value; commas are optional separators.
3. Choose the right numeric form (signed default, `0x`/`0o`/`0d` for unsigned, size/duration suffixes).
4. Prefer pipe strings (`|`) or raw blocks (`~~~`) for multi-word or multi-line text instead of quoting.
5. Use `$()` placeholders for external values; define defaults with `NAME = VALUE` (no colons/dots in the name).
6. Prefix `f` for format strings that combine literals and placeholders.
7. Add `#` comments where helpful.
