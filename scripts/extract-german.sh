#!/bin/sh
# Convert the German service books (PDF, liturgie.obkd.de) into poppler's
# XML, which keeps each line's colour and position; the importer cuts the
# texts out of it (internal/german).
#
#   scripts/extract-german.sh [DE_PRAYER_DIR] [OUT_DIR]
#
# Defaults: $DE_PRAYER_DIR, var/german. Needs `pdftohtml` (poppler-utils).
set -eu
src=${1:-${DE_PRAYER_DIR:?set DE_PRAYER_DIR or pass it}}
out=${2:-var/german}
command -v pdftohtml >/dev/null || { echo "pdftohtml not found" >&2; exit 1; }
mkdir -p "$out"
find "$src" -maxdepth 1 -name '*.pdf' | sort | while read -r f; do
	pdftohtml -xml -i -q -stdout "$f" > "$out/$(basename "$f" .pdf).xml"
done
