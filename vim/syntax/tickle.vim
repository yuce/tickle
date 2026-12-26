" Vim syntax file
" Language: Tickle Configuration Language
" Maintainer: Yüce Tekol
" Filenames: *.tickle, *.tkl
" Last Change: 2026
"
" Syntax highlighting for Tickle configuration files, kept in sync with
" README.md. In particular this covers the format string forms
" (f"..." f'...' f|... and f~~~ blocks) and their placeholder handling:
" only the double-quoted and single-quoted forms can escape a
" placeholder with \$, while the pipe and raw block forms have no
" escape. The prefix is the lowercase f only; an uppercase F is an
" ordinary letter.

if exists("b:current_syntax")
  finish
endif

let s:cpo_save = &cpo
set cpo&vim

syn case match

" --- Comments -----------------------------------------------------------
" A # starts a comment anywhere outside a string. Pipe strings and raw
" blocks are matched below, so a # inside them stays literal.
syn match tickleComment /#.*$/

" --- Booleans -----------------------------------------------------------
" true and false lex as booleans wherever they appear, so they are never
" bare keys (write "true": 1 for a key named true).
syn keyword tickleBoolean true false

" --- Numbers ------------------------------------------------------------
" Signed and unsigned integers, floats (with a dot and/or an exponent,
" the e of an exponent being case-insensitive), base-prefixed unsigned
" integers (0x, 0o, 0d, 0b; the prefix letter is case-insensitive) and
" strict integers with a lowercase-only size or duration suffix.
" More specific patterns come later so they win at the same position.
syn match tickleNumber /\<\d\+\>/
syn match tickleNumber /\<\d\+\.\d*\%([eE][+-]\?\d\+\)\?/
syn match tickleNumber /\<\d\+[eE][+-]\?\d\+/
syn match tickleNumber /\.\d\+\%([eE][+-]\?\d\+\)\?/
syn match tickleNumber /[+-]\d\+\%(\.\d*\)\?\%([eE][+-]\?\d\+\)\?/
syn match tickleNumber /\<\d\+\%(ns\|us\|ms\|kb\|mb\|gb\|tb\|pb\|eb\|s\|m\|h\)\>/
syn match tickleNumber /\c\<0x[0-9a-f]\+\>\|\<0o[0-7]\+\>\|\<0d[0-9]\+\>\|\<0b[01]\+\>/

" --- Strings ------------------------------------------------------------
" Quoted strings are single-line. The only backslash escapes are
" \n \t \r \\ \" \'; a backslash before anything else is an error.
syn match tickleEscape /\\[ntr\\'"]/ contained
syn match tickleBadEscape /\\[^ntr\\'"]/ contained
syn region tickleStringDouble start=/"/ end=/"/ skip=/\\./ oneline
      \ contains=tickleEscape,tickleBadEscape
syn region tickleStringSingle start=/'/ end=/'/ skip=/\\./ oneline
      \ contains=tickleEscape,tickleBadEscape

" --- Placeholders -------------------------------------------------------
" $(NAME) where NAME is one or more alphanumeric characters, underscores
" or colons. Matched as a value, or inside a format string; plain
" strings do not interpolate.
syn match ticklePlaceholder /\$([A-Za-z0-9_:]\+)\)/

" --- Format strings -----------------------------------------------------
" Prepended with a lowercase f only. Only the double-quoted and
" single-quoted forms can escape a placeholder with \$(; the pipe and
" raw block forms have no escape, so a backslash there is literal and
" $(...) is still a placeholder.
syn match tickleFormatEscape /\\[ntr\\'"$]/ contained
syn match tickleFormatBadEscape /\\[^ntr\\'"$]/ contained
syn region tickleFormatStringDouble start=/\<f"/ end=/"/ skip=/\\./ oneline
      \ contains=ticklePlaceholder,tickleFormatEscape,tickleFormatBadEscape
syn region tickleFormatStringSingle start=/\<f'/ end=/'/ skip=/\\./ oneline
      \ contains=ticklePlaceholder,tickleFormatEscape,tickleFormatBadEscape
" An uppercase F is an ordinary letter, so F"..." is a syntax error.
syn match tickleBadFormat /\<F['"]/

" --- Pipe strings -------------------------------------------------------
" | to the end of the line. A plain pipe string is literal text: no
" placeholder interpolation, no comment. f| is a format string.
syn match ticklePipeString /|.*$/
syn region tickleFormatPipe start=/\<f|/ end=/$/ oneline
      \ contains=ticklePlaceholder

" --- Raw string blocks --------------------------------------------------
" Delimited by lines containing only ~~~. The opening line may only be
" followed by whitespace, the closing line may be indented but must be
" followed by nothing else; a longer run such as ~~~~ neither opens nor
" closes a block. f~~~ opens a format block, closed by a plain ~~~.
syn region tickleRawString start=/^\s*\~\{3}\s*$/ end=/^\s*\~\{3}\s*$/ fold
syn region tickleFormatRaw start=/^\s*f\~\{3}\s*$/ end=/^\s*\~\{3}\s*$/ fold
      \ contains=ticklePlaceholder

" --- Keys ---------------------------------------------------------------
" A key is a chain of bare or double-quoted parts joined by unquoted
" dots; a dot inside quotes is part of the key. Bare parts are ASCII
" letters, digits and underscore. A key is recognised by the colon that
" follows the chain. Defined after the string regions so a quoted key
" wins over a plain string.
syn match tickleKey /\%(\%([A-Za-z0-9_]\+\)\|\%("\%(\\.\|[^"\\]\)*"\)\)\%(\.\%(\%([A-Za-z0-9_]\+\)\|\%("\%(\\.\|[^"\\]\)*"\)\)\)*\)\ze\s*:/

" --- Placeholder defaults -----------------------------------------------
" NAME = VALUE defines a default for $(NAME). The name is a bare word
" followed by =; colons and dots are not allowed in default names.
syn match tickleDefaultName /\<[A-Za-z0-9_]\+\ze\s*=/

" --- Punctuation --------------------------------------------------------
syn match tickleAssign /=/
syn match tickleDelimiter /[{}[\],:]/
syn match tickleDot /\./

" Raw blocks are the only multi-line construct; keep enough look-back
" so a block is not lost when scrolling.
syn sync minlines=100

" --- Highlighting -------------------------------------------------------
hi def link tickleComment Comment
hi def link tickleBoolean Boolean
hi def link tickleNumber Number
hi def link tickleStringDouble String
hi def link tickleStringSingle String
hi def link ticklePipeString String
hi def link tickleRawString String
hi def link tickleFormatStringDouble String
hi def link tickleFormatStringSingle String
hi def link tickleFormatPipe String
hi def link tickleFormatRaw String
hi def link tickleEscape SpecialChar
hi def link tickleFormatEscape SpecialChar
hi def link tickleBadEscape Error
hi def link tickleFormatBadEscape Error
hi def link tickleBadFormat Error
hi def link ticklePlaceholder Special
hi def link tickleKey Identifier
hi def link tickleDefaultName Identifier
hi def link tickleAssign Operator
hi def link tickleDelimiter Delimiter
hi def link tickleDot Delimiter

let b:current_syntax = "tickle"

let &cpo = s:cpo_save
unlet s:cpo_save

" vim: ts=8 sw=2 et
