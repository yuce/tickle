# Tickle Configuration Language

(c) 2025-26 Yüce Tekol.
Licensed under Apache 2.0.

## Configuration Structure

The top level is made of key-value pairs separated by the colon (`:`) character.
Key-value pairs may be optionally separated by a single comma (`,`).
Keys are strings, and values may be one of the data types explained in the next section.
A key must be a string wrapped with double-quotes (`"`), unless it consists of only the lower-and-upper case letters, digits, and underscore.
In that case, the key can be written without quotes.

Here is a sample Tickle file:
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

It is an error to specify the same key more than once.

Nested map values may be accessed by separating the keys by a dot (`.`).
For example the following key-value:

```
key1.key2.key3: "nested value"
```
is equivalent to the following:
```
key1: {
    key2: {
        key3: "nested value"
    }
}
```

If the specified keys already exist, corresponding values are updated, instead of overwriting them.

## Data Types

It supports signed and unsigned integers (64bit), floating point numbers (double), strings, booleans, and their lists, and maps.

Numbers are integers are signed by default, if they start with `+`, `-` or no sign, unless they have a suffix.

If a number starts with one of `0x`, `0o`, or `0d` they are unsigned integers:
* `0x`: a hexadecimal unsigned integer
* `0o`: an octal unsigned integer
* `0d`: a decimal unsigned integer

If a number ends with one of the following suffixes, then it is an unsigned integer:
* `kb`: Multiply its value by `1 << 10`.
* `mb`: Multiply its value by `1 << 20`.
* `gb`: multiply its value by `1 << 30`.
* `tb`: multiply its value by `1 << 40`.
* `pb`: multiply its value by `1 << 50`.
* `eb`: multiply its value by `1 << 60`.

If a number ends with one of the following suffixes, then it is an unsigned integer that reprsents a time duration:
* `ns`: Multiply its value by             `1`.
* `us`: Multiply its value by          `1000`.
* `ms`: Multiply its value by       `1000000`.
* `s`: Multiply its value  by    `1000000000`.
* `m`: Multiply its value  by   `60000000000`.
* `h`: Multiply its value  by `3600000000000`.

If a number has a "dot" in it, then it's a floating point number.

If a value is written in single or double quotes, then it is a string.
It's possible to escape single or double quotes in a string by prepending the backslash (`\`) character to the `"` or `'` character.
A string enclosed in single or double quotes can not span more than one line.

It is possible to create raw, indented string block by enclosing them with a line that ends with `~~~` and a line that ends with `~~~`.
The indentation of the string block is determined by the number of spaces of the first line.
Here is an example:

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

When parsed `my_indented_string` will be equivalent to the following Python string:
```
This is line 1.
This is line 2.
    This is line 3.
        This is line 4.
This is line 5.
```

Unclosed raw string blocks are invalid.

If a line in a raw string block ends with the backslash character, it removes the new line character, so that line is merged with the line below.
For example, consider raw string block:
```
~~~
This is line 1.\
This is line 2.
And this is line 3.\
~~~
```

It is equivalent to the string `"This is line 1.This is line 2.\nAnd this is line 3."`.

A line which is not in a raw string, and starts with the pipe character (`|`) is a string that spans to the end of the line.
Those kinds of strings are trimmed.
Here's an example:
```
build: [
    | rm -f hello  # Make sure hello is created anew
    | cc -o hello hello.c
    | echo "Done!"
] 
```

The code above is equivalent to the following:
```
build: [
    "rm -f hello  # Make sure hello is created anew",
    "cc -o hello hello.c",
    "echo \"Done!\"",
]    
```

If the value is `true`, then it is a true boolean value.
If the value is `false`, then it is a false boolean value.

A map is made of key-value pairs separated by colon (`:`) characters.
The map starts with the `{` character and ends with the `}` character.
A map can contain nested maps and lists.
Key-value pairs may be optionally separated by a single comma (`,`).
A key must be a string wrapped with double-quotes (`"`), unless it consists of only the lower-and-upper case letters, numbers, and underscore.
In that case, the key can be written without quotes.

A list is made of values, optionally separated by a single comma (`,`).
The list starts with the `[` and ends with the `]` character.
A list may contain nested lists, any other value.

## Placeholders

A placeholder contains a value that wasn't known when the configuration file was written.
Placeholders are replaced by their actual values during parsing.

A placeholder is composed of one or more alphanumeric characters (upper/lower case letters and numbers), underscores (`_`), or colons (`:`), enclosed between `$(` and `)`.

For example:
* `$(API_KEY)` – placeholder named `API_KEY`
* `$(E:USER)` – placeholder named `E:USER`
* `$(port_123)` – placeholder named `port_123`

Placeholders are written where a value is expected. The type of the resulting value depends on the actual value substituted at parse time:

```
web_api_key: $(E:SAMPLE_API_KEY)  # evaluates to a string
max_tokens: $(MAX_TOKENS)         # evaluates to an integer
enabled: $(API:enabled)           # evaluates to a boolean
```
If a placeholder is missing, no error is raised, the corresponding entry or list item is removed.
Consider the following example:
```
a: "some-value"
b: $(MISSING)
c: {
    c1: $(MISSING)
    c2: "OK"
}
d: [ 1 $(MISSING) 3]
```
It is equivalent to the following configuration:
````
a: "some-value"
c: {
    c2: "OK"
}
d: [ 1 3]
````

### Default Placeholder Values

A default value for a placeholder can be defined within the configuration file using the `=` character.
The syntax is:

```
PLACEHOLDER = VALUE
```

A default placeholder name must be composed of one or more of upper/lower case letters, numbers, and underscore (`_`). Characters such as colon (`:`) or dot (`.`) are not allowed.

The value can be any data type supported by Tickle.

It is an error to specify the same placeholder more than once.

Here is an example:
```tickle
source = "www"

component: {
    data_source: $(source)
}
```

In this example, `$(model)` will be replaced with `"main"` during parsing, resulting in the following configuration:
```
agent.coder: {
    model: "main"
}
```

If a placeholder has a default value defined in the file, that default is used when no external value is provided.

## Format Strings

A format string is a string that contains one or more placeholders embedded within literal text.
Unlike a plain string whose entire value is a single placeholder, a format string mixes literal text and placeholders, and is rendered to its final form only after all placeholders are resolved.

A format string is written by prepending `f` to the string:

* Double-quoted: `f"Greetings $(name)"`
* Single-quoted: `f'Total Price is $(price) TL'`
* Pipe-style (single line): `f| api_$(key)`
* Multiline: a raw string block whose opening line starts with `f~~~` instead of `~~~`.

Here is an example using each form:

```tickle
greeting: f"Greetings $(name)"
price_message: f'Total Price is $(price) TL'
api_header: f| api_$(key)
welcome: f~~~
    Dear $(name) $(surname),

    Welcome to our site $(site_name).
~~~
```

The following is a complete example showing how format strings are resolved:

```tickle
name = "John"
surname = "Doe"
site_name = | API Central

welcome_message: f| Dear $(name) $(surname), Welcome to our site $(site_name).
```

When parsed and rendered, the output is:

```json
{
    "welcome_message": "Dear John Doe, Welcome to our site API Central."
}
```

If any placeholder within a format string is missing (i.e., has no value and no default), the entire entry or list item containing that format string is removed, consistent with the behavior described in the [Placeholders](#placeholders) section.

## Comments

Lines starting with the `#` character are comment lines.
It is also possible to add a comment in the same line after a value.
