" Vim syntax file
" Language:    Tickle Configuration Language
" Maintainer:  
" Last Change: 2026-09-12
" Version:     1.4

if exists("b:current_syntax")
  finish
endif

" Case sensitive matching
syn case match

" Comments - lines starting with # or inline after values
syn match tickleComment "#.*$" contains=tickleTodo
syn keyword tickleTodo contained TODO FIXME XXX NOTE HACK BUG

" Booleans
syn keyword tickleBoolean true false

" Placeholders - $(NAME) where NAME is alphanumeric, underscore, or colon
syn match ticklePlaceholder "\v\$\([a-zA-Z0-9_:]+\)"

" Default placeholder values - PLACEHOLDER = VALUE
" The placeholder name consists of letters, digits, and underscores (no colons or dots).
" NOTE: Vim's NFA regexp engine rejects two adjacent multi (quantified) atoms.
" \ze is zero-width and does not break adjacency, so "\v...\+\ze\s*=" fails.
" We handle the no-space and single-space cases with separate patterns instead.
syn match tickleDefaultPlaceholderName "\v[a-zA-Z0-9_]+\ze="
syn match tickleDefaultPlaceholderName "\v[a-zA-Z0-9_]+[ \t]\ze="
syn match tickleAssignment "="

" Numbers - Signed integers (default)
syn match tickleInteger "\v[+-]?\d+"

" Numbers - Floating point
syn match tickleFloat "\v[+-]?\d+\.\d+"

" Numbers - Hexadecimal unsigned integers
syn match tickleHex "\v0x[0-9a-fA-F]+"

" Numbers - Octal unsigned integers
syn match tickleOctal "\v0o[0-7]+"

" Numbers - Decimal unsigned integers (explicit)
syn match tickleDecimal "\v0d\d+"

" Numbers with byte suffixes (kb, mb, gb, tb, pb, eb)
syn match tickleByteSize "\v\d+(kb|mb|gb|tb|pb|eb)"

" Numbers with time duration suffixes (ns, us, ms, s, m, h)
syn match tickleDuration "\v\d+(ns|us|ms|s|m|h)"

" Strings - double quoted
syn region tickleString start='"' skip='\\"' end='"' oneline contains=tickleEscape

" Strings - single quoted
syn region tickleString start="'" skip="\\'" end="'" oneline contains=tickleEscape

" Escape sequences in strings
syn match tickleEscape contained "\\[\"']"

" Format strings (f-prefixed) - a string containing embedded placeholders.
" A format string always begins with the letter 'f', one position before the
" quote / pipe / tilde that would start a regular string, so by Vim's priority
" rule 3 it wins over the plain-string rules below even though it is defined
" first. Each form contains ticklePlaceholder so its embedded placeholders are
" highlighted as variables.
syn region tickleFormatString start='f"' skip='\\"' end='"' oneline contains=tickleEscape,ticklePlaceholder
syn region tickleFormatString start="f'" skip="\\'" end="'" oneline contains=tickleEscape,ticklePlaceholder
syn match tickleFormatString "\vf\|.*$" contains=ticklePlaceholder
syn region tickleFormatString start="^f\~\~\~$" end="^\s*\~\~\~$" contains=tickleRawEscape,ticklePlaceholder

" Raw string blocks (multiline)
syn region tickleRawString start="\~\~\~$" end="^\s*\~\~\~$" contains=tickleRawEscape

" Inside raw strings: backslash sequences at end of line (line continuation or escaped backslash)
syn match tickleRawEscape contained "\\+$"

" Pipe strings (| to end of line)
syn match ticklePipeString "\v\|.*$"

" Keys - unquoted (alphanumeric, underscore only; dots allowed as segment separators)
" NOTE: Same NFA constraint as above. We use a single quantified character class
" instead of two adjacent quantified atoms.
syn match tickleKey "\v[a-zA-Z_][a-zA-Z0-9_.]*\ze:"
syn match tickleKey "\v[a-zA-Z_][a-zA-Z0-9_.]+[ \t]\ze:"
syn match tickleKey "\v[a-zA-Z_][ \t]\ze:"

" Keys - quoted (for keys with special characters)
" The last atom before \ze is a single " character, so \s* after it is safe.
syn match tickleQuotedKey '"\([^"\\]\|\\.\)*"\ze\s*:' contains=tickleEscape

" Delimiters
syn match tickleDelimiter "[:{}\[\],]"

" Colon separator (can be highlighted differently if desired)
syn match tickleColon ":"

" Define highlight groups
hi def link tickleComment     Comment
hi def link tickleTodo        Todo
hi def link tickleBoolean     Boolean
hi def link ticklePlaceholder Variable
hi def link tickleDefaultPlaceholderName Variable
hi def link tickleAssignment  Keyword
hi def link tickleInteger     Number
hi def link tickleFloat       Float
hi def link tickleHex         Number
hi def link tickleOctal       Number
hi def link tickleDecimal     Number
hi def link tickleByteSize    Number
hi def link tickleDuration    Number
hi def link tickleString      String
hi def link tickleRawString   String
hi def link ticklePipeString  String
hi def link tickleEscape      SpecialChar
hi def link tickleFormatString String
hi def link tickleKey         Identifier
hi def link tickleQuotedKey   Identifier
hi def link tickleDelimiter   Delimiter
hi def link tickleColon       Operator
hi def link tickleRawEscape   SpecialChar

let b:current_syntax = "tickle"
