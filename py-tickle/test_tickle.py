"""Tests for the Tickle parser."""

import pytest
from datetime import timedelta

from tickle import (
    parse,
    Duration,
    DuplicateKeyError,
    TypeChangeError,
    TickleError,
)


class TestSimpleKeyValue:
    def test_string_value(self):
        result = parse('key1: "VALUE1"')
        assert result == {'key1': 'VALUE1'}

    def test_integer_value(self):
        result = parse('key2: 10')
        assert result == {'key2': 10}

    def test_negative_integer(self):
        result = parse('num: -42')
        assert result == {'num': -42}

    def test_positive_integer(self):
        result = parse('num: +42')
        assert result == {'num': 42}

    def test_float_value(self):
        result = parse('key5: 3.14')
        assert result == {'key5': 3.14}

    def test_negative_float(self):
        result = parse('num: -3.14')
        assert result == {'num': -3.14}

    def test_bool_true(self):
        result = parse('key3: true')
        assert result == {'key3': True}

    def test_bool_false(self):
        result = parse('key4: false')
        assert result == {'key4': False}

    def test_multiple_key_values(self):
        result = parse('''
            key1: "VALUE1"
            key2: 10
            key3: true
            key4: false
            key5: 3.14
        ''')
        assert result == {
            'key1': 'VALUE1',
            'key2': 10,
            'key3': True,
            'key4': False,
            'key5': 3.14,
        }


class TestQuotedKeys:
    def test_quoted_key_with_spaces(self):
        result = parse('"key with spaces": "value"')
        assert result == {'key with spaces': 'value'}

    def test_true_as_key(self):
        result = parse('true: false')
        assert result == {'true': False}

    def test_false_as_key(self):
        result = parse('false: true')
        assert result == {'false': True}


class TestMaps:
    def test_nested_map(self):
        result = parse('''
            outer: {
                inner: "nested"
                num: 42
            }
        ''')
        assert result == {
            'outer': {
                'inner': 'nested',
                'num': 42,
            }
        }

    def test_empty_map(self):
        result = parse('empty: {}')
        assert result == {'empty': {}}

    def test_inline_map(self):
        result = parse('map: {key1: "value1"}')
        assert result == {'map': {'key1': 'value1'}}


class TestLists:
    def test_list_with_mixed_values(self):
        result = parse('''
            items: [
                "item1"
                true
                "item3"
                4
            ]
        ''')
        assert result == {
            'items': ['item1', True, 'item3', 4]
        }

    def test_empty_list(self):
        result = parse('empty: []')
        assert result == {'empty': []}

    def test_inline_list(self):
        result = parse('items: ["a", "b", "c"]')
        assert result == {'items': ['a', 'b', 'c']}


class TestDottedKeys:
    def test_simple_dotted_key(self):
        result = parse('key1.key2.key3: "nested value"')
        assert result == {
            'key1': {
                'key2': {
                    'key3': 'nested value'
                }
            }
        }

    def test_merge_dotted_keys(self):
        result = parse('''
            outer.inner1: "value1"
            outer.inner2: "value2"
        ''')
        assert result == {
            'outer': {
                'inner1': 'value1',
                'inner2': 'value2',
            }
        }


class TestHexNumbers:
    def test_hex_lowercase(self):
        result = parse('hex: 0xff')
        assert result == {'hex': 255}

    def test_hex_uppercase(self):
        result = parse('hex: 0xFF')
        assert result == {'hex': 255}

    def test_hex_mixed(self):
        result = parse('hex: 0xAbCd')
        assert result == {'hex': 0xABCD}


class TestOctalNumbers:
    def test_octal(self):
        result = parse('octal: 0o77')
        assert result == {'octal': 63}

    def test_octal_uppercase(self):
        result = parse('octal: 0O77')
        assert result == {'octal': 63}


class TestBinaryNumbers:
    def test_binary(self):
        result = parse('binary: 0b1001')
        assert result == {'binary': 9}

    def test_binary_uppercase(self):
        result = parse('binary: 0B1010')
        assert result == {'binary': 10}


class TestDecimalUnsigned:
    def test_decimal_unsigned(self):
        result = parse('num: 0d42')
        assert result == {'num': 42}


class TestSizeUnits:
    def test_kilobytes(self):
        result = parse('size: 1kb')
        assert result == {'size': 1 << 10}

    def test_megabytes(self):
        result = parse('size: 1mb')
        assert result == {'size': 1 << 20}

    def test_gigabytes(self):
        result = parse('size: 1gb')
        assert result == {'size': 1 << 30}

    def test_terabytes(self):
        result = parse('size: 1tb')
        assert result == {'size': 1 << 40}

    def test_petabytes(self):
        result = parse('size: 1pb')
        assert result == {'size': 1 << 50}

    def test_exabytes(self):
        result = parse('size: 1eb')
        assert result == {'size': 1 << 60}

    def test_size_with_value(self):
        result = parse('size: 300kb')
        assert result == {'size': 300 * (1 << 10)}


class TestDurationUnits:
    def test_nanoseconds(self):
        result = parse('duration: 1ns')
        assert result['duration'] == Duration(1)

    def test_microseconds(self):
        result = parse('duration: 1us')
        assert result['duration'] == Duration(1000)

    def test_milliseconds(self):
        result = parse('duration: 1ms')
        assert result['duration'] == Duration(1000000)

    def test_seconds(self):
        result = parse('duration: 1s')
        assert result['duration'] == Duration(1000000000)

    def test_minutes(self):
        result = parse('duration: 1m')
        assert result['duration'] == Duration(60000000000)

    def test_hours(self):
        result = parse('duration: 1h')
        assert result['duration'] == Duration(3600000000000)

    def test_duration_30_minutes(self):
        result = parse('duration: 30m')
        assert result['duration'] == Duration(30 * 60000000000)


class TestStrings:
    def test_single_quote_string(self):
        result = parse("key: 'single quoted'")
        assert result == {'key': 'single quoted'}

    def test_escaped_double_quote(self):
        result = parse(r'key: "escaped \"quote\""')
        assert result == {'key': 'escaped "quote"'}

    def test_escaped_single_quote(self):
        result = parse(r"key: 'escaped \'quote\''")
        assert result == {'key': "escaped 'quote'"}

    def test_escape_sequences(self):
        result = parse(r'key: "line1\nline2\ttab"')
        assert result == {'key': 'line1\nline2\ttab'}


class TestPipeStrings:
    def test_pipe_string_in_list(self):
        result = parse('''
build: [
    | rm -f hello  # Make sure hello is created anew
    | cc -o hello hello.c
    | echo "Done!"
]
''')
        assert result == {
            'build': [
                'rm -f hello  # Make sure hello is created anew',
                'cc -o hello hello.c',
                'echo "Done!"',
            ]
        }

    def test_pipe_string_as_value(self):
        result = parse('cmd: | echo "hello world"')
        assert result == {'cmd': 'echo "hello world"'}

    def test_pipe_string_trimmed(self):
        result = parse('cmd: |   spaced content   ')
        assert result == {'cmd': 'spaced content'}

    def test_pipe_string_with_special_chars(self):
        result = parse('cmd: | grep "pattern" file.txt | wc -l')
        assert result == {'cmd': 'grep "pattern" file.txt | wc -l'}


class TestRawStringBlocks:
    def test_simple_raw_string(self):
        result = parse('''
my_string:
    ~~~
    This is line 1.
    This is line 2.
        This is line 3.
            This is line 4.
    This is line 5.
    ~~~
''')
        expected = '''This is line 1.
This is line 2.
    This is line 3.
        This is line 4.
This is line 5.
'''
        assert result['my_string'] == expected

    def test_raw_string_backslash_continuation(self):
        """Test backslash line continuation in raw string blocks."""
        result = parse('''
my_string:
    ~~~
    This is line 1.\\
    This is line 2.
    And this is line 3.\\
    ~~~
''')
        expected = "This is line 1.This is line 2.\nAnd this is line 3."
        assert result['my_string'] == expected

    def test_raw_string_escaped_backslash(self):
        """Test escaped backslash at end of line (\\\\)."""
        result = parse('''
my_string:
    ~~~
    This is line 1.\\\\
    This is line 2.
    ~~~
''')
        expected = "This is line 1.\\\nThis is line 2.\n"
        assert result['my_string'] == expected

    def test_raw_string_multiple_continuations(self):
        """Test multiple lines merged with backslash continuations."""
        result = parse('''
my_string:
    ~~~
    Line 1.\\
    Line 2.\\
    Line 3.
    ~~~
''')
        expected = "Line 1.Line 2.Line 3.\n"
        assert result['my_string'] == expected


class TestComments:
    def test_comment_line(self):
        result = parse('''
# This is a comment
key1: "value1"
''')
        assert result == {'key1': 'value1'}

    def test_inline_comment(self):
        result = parse('key1: "value1" # inline comment')
        assert result == {'key1': 'value1'}

    def test_multiple_comments(self):
        result = parse('''
# Comment 1
key1: "value1"
key2: 42 # inline comment
# Comment 2
key3: true
''')
        assert result == {
            'key1': 'value1',
            'key2': 42,
            'key3': True,
        }


class TestCommas:
    def test_optional_commas(self):
        result = parse('key1: "value1", key2: 42, key3: true')
        assert result == {
            'key1': 'value1',
            'key2': 42,
            'key3': True,
        }


class TestEmptyInput:
    def test_empty_string(self):
        result = parse('')
        assert result == {}

    def test_whitespace_only(self):
        result = parse('   \n\n   ')
        assert result == {}

    def test_comments_only(self):
        result = parse('# just a comment')
        assert result == {}


class TestErrors:
    def test_duplicate_key_error(self):
        with pytest.raises(DuplicateKeyError):
            parse('''
                key: 1
                key: 2
            ''')

    def test_type_change_error(self):
        with pytest.raises(TypeChangeError):
            parse('''
                key: 1
                key.sub: 2
            ''')


class TestComplexConfig:
    def test_full_config(self):
        config = '''
string1: "STRING"
float: 123.34
duration1: 30m
block_size: 300kb

false: false
true: true

signed1: 123
signed2: -123
signed3: +123

unsigned1: 0b1001
unsigned2: 0o1234
unsigned3: 0d123
unsigned4: 0xfff

map1: {}
map2: {key1: "value1"}
map3: {
    key2: "value2"
    key3: 3
    key4: false
}
map4: {
    key5: 'five'
    key6: {
        key7: 123
        key8: ["foo", "bar", 0d456]
    }
}
'''
        result = parse(config)

        assert result['string1'] == 'STRING'
        assert result['float'] == 123.34
        assert result['duration1'] == Duration(30 * 60000000000)
        assert result['block_size'] == 300 * 1024

        assert result['false'] is False
        assert result['true'] is True

        assert result['signed1'] == 123
        assert result['signed2'] == -123
        assert result['signed3'] == 123

        assert result['unsigned1'] == 0b1001
        assert result['unsigned2'] == 0o1234
        assert result['unsigned3'] == 123
        assert result['unsigned4'] == 0xfff

        assert result['map1'] == {}
        assert result['map2'] == {'key1': 'value1'}
        assert result['map3'] == {'key2': 'value2', 'key3': 3, 'key4': False}
        assert result['map4'] == {
            'key5': 'five',
            'key6': {
                'key7': 123,
                'key8': ['foo', 'bar', 456]
            }
        }


if __name__ == '__main__':
    pytest.main([__file__, '-v'])
