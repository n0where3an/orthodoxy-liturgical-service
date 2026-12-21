"""Build Unicode web fonts from the local legacy TTF collection (requires fontTools)."""
from pathlib import Path
import sys
from fontTools.ttLib import TTFont
from fontTools.ttLib.tables._g_l_y_f import Glyph
from fontTools.feaLib.builder import addOpenTypeFeaturesFromString

SOURCE = Path(sys.argv[1]).expanduser() if len(sys.argv) > 1 else Path.home() / "projects/orthodoxy-texts/ttf"
OUT = Path(__file__).resolve().parents[1] / "cmd/liturgy-web/static/fonts"

# Unicode characters -> legacy character slots. Never expose the old mappings
# for Latin letters or digits: absent glyphs must fall back to another font.
COMMON = dict(zip("ѢѣѠѡѾѿѮѯѰѱѴѵѲѳѸѹꙊꙋꙖꙗѦѧѺѻѽ",
                  "ЭэWwTtXxPpVvFfUuУуЯяZzOoq", strict=True))
UCS = dict(zip("ІіїЇЄєЅѕ́̀҆̑҃̾ⷭⷣⷬⷪⷢⷯⷱ҂", "IiіІЕєЅѕ123678cd>bg<?¤", strict=True))
KNI = dict(zip("ІіїЇЄєЅѕ́̀҆̑҃ⷭⷣⷬⷪⷢⷯⷱ҂", "I~iIЕеSs('hk1cdrng¬ј†", strict=True))

def build(path):
    font = TTFont(path, recalcTimestamp=False)
    old = font.getBestCmap()
    kni = path.stem == "knijitsa"
    mapping = {c: c for c in " !(),-.:;«»" + "".join(chr(i) for i in range(0x410, 0x450))}
    mapping.update(COMMON)
    mapping.update(KNI if kni else UCS)
    if kni:
        mapping.update(dict(zip("ѦѧѾѿѸѹѺѻѽꙖꙗ", "Яя–—YyОо@Ёё", strict=True)))
        mapping.update({"(": "{", ")": "}", "О": "O", "о": "o"})
    cmap = {ord(c): old[ord(slot)] for c, slot in mapping.items() if ord(slot) in old}
    # These fonts draw the covering mark together with the superscript.
    font["glyf"]["cover"] = Glyph()
    font["hmtx"]["cover"] = (0, 0)
    cmap[0x487] = "cover"
    for table in font["cmap"].tables:
        if table.isUnicode():
            table.cmap = cmap
    font["cmap"].tables = [t for t in font["cmap"].tables if t.isUnicode()]
    # Use the existing combined breathing + accent glyphs without changing
    # the Unicode text in the document or on the clipboard.
    for tag in ("hdmx", "LTSH", "VDMX"):
        if tag in font:
            del font[tag]
    breathing = cmap[0x486]
    rules = []
    for mark, slot in zip("́̀", "ba" if kni else "45"):
        rules.append(f"sub {breathing} {cmap[ord(mark)]} by {old[ord(slot)]};")
    addOpenTypeFeaturesFromString(font, "feature ccmp { " + " ".join(rules) + " } ccmp;", tables=["GSUB"])
    font.flavor = "woff"
    font.save(OUT / (path.stem + ".woff"))

if __name__ == "__main__":
    OUT.mkdir(exist_ok=True)
    for name in ("HirmUcs8 HirmCUcs8 HirmIEUcs8 HirmCIEUcs8 HirmSoUcs8 HirmSoCUcs8 "
                 "HirmSoIEUcs8 HirmSoCIEUcs8 IrmUcs IrmCUcs IrmSoUcs IrmSoCUcs knijitsa").split():
        build(SOURCE / (name + ".ttf"))
