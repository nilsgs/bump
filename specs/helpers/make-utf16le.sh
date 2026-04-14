#!/bin/sh
# Usage: make-utf16le <output-file> <content>
# Writes <content> followed by a newline to <output-file> as UTF-16 LE with BOM.
{ printf '\377\376'; printf '%s\n' "$2" | iconv -f UTF-8 -t UTF-16LE; } > "$1"
