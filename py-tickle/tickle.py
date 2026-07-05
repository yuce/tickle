"""
Tickle Configuration Language Parser

A Python parser for the Tickle configuration language using the Lark library.
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from datetime import timedelta
from pathlib import Path
from typing import Any, Union

from lark import Lark, Transformer, v_args, Token

# Type aliases
TickleValue = Union[int, float, str, bool, timedelta, dict, list, None]


class TickleError(Exception):
    """Base exception for Tickle parser errors."""
    pass


class DuplicateKeyError(TickleError):
    """Raised when a key is specified more than once."""
    def __init__(self, key: str):
        self.key = key
        super().__init__(f"duplicate key: '{key}'")


class TypeChangeError(TickleError):
    """Raised when attempting to change the type of an existing key."""
    def __init__(self, key: str, old_type: type, new_type: type):
        self.key = key
        self.old_type = old_type
        self.new_type = new_type
        super().__init__(f"type error: cannot change type of key '{key}' from {old_type.__name__} to {new_type.__name__}")


@dataclass
class Duration:
    """Represents a time duration in nanoseconds."""
    nanoseconds: int

    def to_timedelta(self) -> timedelta:
        """Convert to Python timedelta."""
        return timedelta(microseconds=self.nanoseconds / 1000)

    def __eq__(self, other):
        if isinstance(other, Duration):
            return self.nanoseconds == other.nanoseconds
        if isinstance(other, timedelta):
            return self.to_timedelta() == other
        return False

    def __repr__(self):
        return f"Duration({self.nanoseconds}ns)"


# Size multipliers
SIZE_MULTIPLIERS = {
    'kb': 1 << 10,
    'mb': 1 << 20,
    'gb': 1 << 30,
    'tb': 1 << 40,
    'pb': 1 << 50,
    'eb': 1 << 60,
}

# Duration multipliers (in nanoseconds)
DURATION_MULTIPLIERS = {
    'ns': 1,
    'us': 1000,
    'ms': 1000000,
    's':  1000000000,
    'm':  60000000000,
    'h':  3600000000000,
}


def _unescape_string(s: str) -> str:
    """Unescape a string literal."""
    result = []
    i = 0
    while i < len(s):
        if s[i] == '\\' and i + 1 < len(s):
            next_char = s[i + 1]
            if next_char == 'n':
                result.append('\n')
            elif next_char == 't':
                result.append('\t')
            elif next_char == 'r':
                result.append('\r')
            elif next_char == '\\':
                result.append('\\')
            elif next_char == '"':
                result.append('"')
            elif next_char == "'":
                result.append("'")
            else:
                result.append(next_char)
            i += 2
        else:
            result.append(s[i])
            i += 1
    return ''.join(result)


def _expand_tabs(s: str, tab_width: int = 4) -> str:
    """Expand tabs to spaces."""
    result = []
    col = 0
    for c in s:
        if c == '\t':
            spaces = tab_width - (col % tab_width)
            result.append(' ' * spaces)
            col += spaces
        else:
            result.append(c)
            col += 1
    return ''.join(result)


def _process_raw_string(s: str) -> str:
    """Process a raw string block, handling indentation and backslash continuation."""
    # Remove opening and closing ~~~
    lines = s.split('\n')

    # Find the opening ~~~ line and closing ~~~ line
    start_idx = 0
    end_idx = len(lines) - 1

    for i, line in enumerate(lines):
        if line.strip() == '~~~':
            start_idx = i
            break

    for i in range(len(lines) - 1, -1, -1):
        if lines[i].strip() == '~~~':
            end_idx = i
            break

    # Get content lines (between opening and closing ~~~)
    content_lines = lines[start_idx + 1:end_idx]

    if not content_lines:
        return '\n'

    # Expand tabs and find minimum indentation
    expanded_lines = [_expand_tabs(line) for line in content_lines]

    min_indent = float('inf')
    for line in expanded_lines:
        if line.strip():  # Non-empty line
            indent = len(line) - len(line.lstrip())
            min_indent = min(min_indent, indent)

    if min_indent == float('inf'):
        min_indent = 0

    # Strip base indentation
    result_lines = []
    for line in expanded_lines:
        if line.strip():
            result_lines.append(line[min_indent:].rstrip('\r'))
        else:
            result_lines.append('')

    # Handle backslash line continuation
    # A line ending with a single backslash (not doubled) merges with the next line
    processed_lines = []
    i = 0
    while i < len(result_lines):
        line = result_lines[i]
        # Check if line ends with a backslash continuation
        # We need to handle \\ (escaped backslash) and \ (continuation)
        if line.endswith('\\\\'):
            # Escaped backslash: \\ at end of line means literal backslash
            # Remove the escaping (\\ -> \) and don't merge
            processed_lines.append(line[:-1])  # Remove the extra backslash -> keep one
            processed_lines.append("\n")
            i += 1
        elif line.endswith('\\'):
            # Line continuation: merge with next line
            # Remove the trailing backslash and join with the next line
            merged = line[:-1]  # Remove the backslash
            i += 1
            # Keep merging subsequent lines that also end with backslash
            while i < len(result_lines):
                next_line = result_lines[i]
                if next_line.endswith('\\\\'):
                    # Escaped backslash on next line, stop merging
                    merged += next_line[:-1] + "\n"  # \\ -> \
                    i += 1
                    break
                elif next_line.endswith('\\'):
                    merged += next_line[:-1]
                    i += 1
                else:
                    merged += next_line + "\n"
                    i += 1
                    break
            processed_lines.append(merged)
        else:
            processed_lines.append(line)
            processed_lines.append("\n")
            i += 1

    return ''.join(processed_lines)


def _set_dotted_key(target: dict, keys: list[str], value: Any) -> None:
    """Set a value at a dotted key path, creating nested dicts as needed."""
    if len(keys) == 1:
        key = keys[0]
        if key in target:
            existing = target[key]
            # Allow merging maps
            if isinstance(existing, dict) and isinstance(value, dict):
                _merge_dicts(existing, value)
                return
            # Check for type change
            if type(existing) != type(value):
                raise TypeChangeError(key, type(existing), type(value))
            raise DuplicateKeyError(key)
        target[key] = value
        return

    # Navigate/create nested dicts
    current = target
    for i, key in enumerate(keys[:-1]):
        if key in current:
            existing = current[key]
            if not isinstance(existing, dict):
                raise TypeChangeError(key, type(existing), dict)
            current = existing
        else:
            new_dict = {}
            current[key] = new_dict
            current = new_dict

    # Set final key
    final_key = keys[-1]
    if final_key in current:
        existing = current[final_key]
        if isinstance(existing, dict) and isinstance(value, dict):
            _merge_dicts(existing, value)
            return
        if type(existing) != type(value):
            raise TypeChangeError(final_key, type(existing), type(value))
        raise DuplicateKeyError('.'.join(keys))
    current[final_key] = value


def _merge_dicts(target: dict, source: dict) -> None:
    """Merge source dict into target dict."""
    for key, value in source.items():
        if key in target:
            existing = target[key]
            if isinstance(existing, dict) and isinstance(value, dict):
                _merge_dicts(existing, value)
            elif type(existing) != type(value):
                raise TypeChangeError(key, type(existing), type(value))
            else:
                raise DuplicateKeyError(key)
        else:
            target[key] = value


class TickleTransformer(Transformer):
    """Transform the parse tree into Python objects."""

    def start(self, items):
        result = {}
        for keys, value in items:
            _set_dotted_key(result, keys, value)
        return result

    def key_value_pair(self, items):
        keys = items[0]  # dotted_key returns a list of key strings
        value = items[1]
        return (keys, value)

    def dotted_key(self, items):
        return list(items)

    def key(self, items):
        token = items[0]
        if isinstance(token, Token):
            if token.type == 'IDENT':
                return str(token)
            elif token.type == 'ESCAPED_STRING':
                # Remove quotes and unescape
                return _unescape_string(str(token)[1:-1])
        return str(token)

    def key_true(self, items):
        return "true"

    def key_false(self, items):
        return "false"

    def string(self, items):
        # Remove quotes and unescape
        s = str(items[0])
        return _unescape_string(s[1:-1])

    def single_string(self, items):
        # Remove quotes and unescape
        s = str(items[0])
        return _unescape_string(s[1:-1])

    def raw_string(self, items):
        return _process_raw_string(str(items[0]))

    def pipe_string(self, items):
        # Remove leading | and trim
        s = str(items[0])
        return s[1:].strip()

    def hex_number(self, items):
        return int(str(items[0]), 16)

    def octal_number(self, items):
        s = str(items[0])
        # Remove 0o prefix
        return int(s[2:], 8)

    def binary_number(self, items):
        s = str(items[0])
        # Remove 0b prefix
        return int(s[2:], 2)

    def decimal_unsigned(self, items):
        s = str(items[0])
        # Remove 0d prefix
        return int(s[2:], 10)

    def size_number(self, items):
        s = str(items[0]).lower()
        # Extract number and suffix
        for suffix in ['kb', 'mb', 'gb', 'tb', 'pb', 'eb']:
            if s.endswith(suffix):
                num = int(s[:-2])
                return num * SIZE_MULTIPLIERS[suffix]
        raise ValueError(f"Invalid size number: {s}")

    def duration_number(self, items):
        s = str(items[0]).lower()
        # Extract number and suffix
        for suffix in ['ns', 'us', 'ms']:
            if s.endswith(suffix):
                num = int(s[:-2])
                return Duration(num * DURATION_MULTIPLIERS[suffix])
        for suffix in ['s', 'm', 'h']:
            if s.endswith(suffix):
                num = int(s[:-1])
                return Duration(num * DURATION_MULTIPLIERS[suffix])
        raise ValueError(f"Invalid duration number: {s}")

    def float_number(self, items):
        return float(str(items[0]))

    def signed_int(self, items):
        return int(str(items[0]))

    def true(self, items):
        return True

    def false(self, items):
        return False

    def map_value(self, items):
        result = {}
        for keys, value in items:
            _set_dotted_key(result, keys, value)
        return result

    def list_value(self, items):
        return list(items)


# Load grammar
_GRAMMAR_PATH = Path(__file__).parent / 'tickle.lark'
_parser = None


def _get_parser() -> Lark:
    """Get or create the Lark parser (lazy initialization)."""
    global _parser
    if _parser is None:
        with open(_GRAMMAR_PATH) as f:
            grammar = f.read()
        _parser = Lark(grammar, parser='lalr', transformer=TickleTransformer())
    return _parser


def parse(text: str) -> dict:
    """
    Parse a Tickle configuration string.

    Args:
        text: The Tickle configuration text to parse.

    Returns:
        A dictionary containing the parsed configuration.

    Raises:
        TickleError: If there's a parsing error.
        DuplicateKeyError: If a key is specified more than once.
        TypeChangeError: If attempting to change the type of an existing key.
    """
    parser = _get_parser()
    try:
        return parser.parse(text)
    except Exception as e:
        if isinstance(e, TickleError):
            raise
        raise TickleError(f"Parse error: {e}") from e


def parse_file(path: Union[str, Path]) -> dict:
    """
    Parse a Tickle configuration file.

    Args:
        path: Path to the Tickle configuration file.

    Returns:
        A dictionary containing the parsed configuration.
    """
    with open(path) as f:
        return parse(f.read())


__all__ = [
    'parse',
    'parse_file',
    'Duration',
    'TickleError',
    'DuplicateKeyError',
    'TypeChangeError',
]
