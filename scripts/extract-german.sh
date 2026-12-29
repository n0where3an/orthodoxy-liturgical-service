#!/bin/sh
# Convert the German service books into what the importer cuts the texts out
# of (internal/german): the PDFs of the OBKD (liturgie.obkd.de) into poppler's
# XML, which keeps each line's colour and position; the hours from
# 3u6-Stunde.pdf and from a local copy of www.orthodoxer-gottesdienst.de
# (its pages are copied under the names used in data/german/units.yaml).
#
#   scripts/extract-german.sh [DE_PRAYER_DIR] [OUT_DIR]
#
# Defaults: $DE_PRAYER_DIR, var/german. $DE_HOURS_PDF and $DE_SITE_DIR are
# optional: without them most of the hours have no German. The three are
# read from ./.env too, as liturgy-admin reads it (the environment wins, ~
# is expanded). Needs `pdftohtml` (poppler-utils).
set -eu

# dotenv KEY: the value of KEY in ./.env, quotes trimmed, ~ expanded.
dotenv() {
	[ -f .env ] || return 0
	v=$(sed -n "s/^[[:space:]]*\(export[[:space:]]\{1,\}\)\{0,1\}$1[[:space:]]*=//p" .env | head -n 1 |
		sed "s/^[[:space:]]*//; s/[[:space:]]*\$//; s/^[\"']//; s/[\"']\$//")
	case $v in
	"~") v=$HOME ;;
	"~/"*) v=$HOME/${v#"~/"} ;;
	esac
	printf '%s' "$v"
}
for k in DE_PRAYER_DIR DE_HOURS_PDF DE_SITE_DIR; do
	eval "isset=\${$k+x}"
	if [ -z "$isset" ] && v=$(dotenv "$k") && [ -n "$v" ]; then
		eval "$k=\$v"
		export "$k"
	fi
done

src=${1:-${DE_PRAYER_DIR:?set DE_PRAYER_DIR or pass it}}
out=${2:-var/german}
command -v pdftohtml >/dev/null || { echo "pdftohtml not found" >&2; exit 1; }
mkdir -p "$out"
find "$src" -maxdepth 1 -name '*.pdf' | sort | while read -r f; do
	pdftohtml -xml -i -q -stdout "$f" > "$out/$(basename "$f" .pdf).xml"
done

if [ -n "${DE_HOURS_PDF:-}" ]; then
	pdftohtml -xml -i -q -stdout "$DE_HOURS_PDF" > "$out/3u6-Stunde.xml"
fi
if [ -n "${DE_SITE_DIR:-}" ]; then
	page() { # name, file of the copy
		if [ -f "$DE_SITE_DIR/$2" ]; then
			cp "$DE_SITE_DIR/$2" "$out/orthodoxer-gottesdienst $1.html"
		else
			echo "$DE_SITE_DIR/$2 not found" >&2
		fi
	}
	page "Stunden" "index.php?datum=20261219.html"
	page "Karfreitag" "index.php?datum=20250419&dienst=vesper.html"
	page "Weihnachten" "index.php?datum=20250107&dienst=vesperlit.html"
	page "Theophanie" "index.php?datum=20240119&dienst=vesperlit.html"
	page "Oktoich 56" "anzeige.php?id=56&buch=oktoich.html"
fi
