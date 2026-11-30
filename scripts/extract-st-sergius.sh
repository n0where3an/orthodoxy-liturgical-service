#!/bin/sh
# Convert the service books of st-sergius.org (PDF) into text for the
# importer: the civil-script Slavonic editions (RussMN, RussOK, RussTR,
# RussPT; internal/civil) and the English ones (Emenaion, menaion,
# oktiochos, triod, pent).
#
#   scripts/extract-st-sergius.sh [ST_SERGIUS_DIR] [OUT_DIR]
#
# Defaults: $ST_SERGIUS_DIR (the "services" directory), var/st-sergius.
# Needs `pdftotext` (poppler-utils).
set -eu
src=${1:-${ST_SERGIUS_DIR:?set ST_SERGIUS_DIR or pass it}}
out=${2:-var/st-sergius}
command -v pdftotext >/dev/null || { echo "pdftotext not found" >&2; exit 1; }
for d in RussMN RussOK RussTR RussPT Emenaion menaion oktiochos triod pent; do
	[ -d "$src/$d" ] || continue
	mkdir -p "$out/$d"
	for f in "$src/$d"/*.pdf; do
		pdftotext -enc UTF-8 "$f" "$out/$d/$(basename "$f" .pdf).txt" 2>/dev/null ||
			echo "warning: $f could not be converted" >&2
	done
done
