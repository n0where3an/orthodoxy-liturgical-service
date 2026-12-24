#!/usr/bin/env python3
"""Служба гражданским шрифтом (размеченный .src.txt) -> HIP-7, cp1251.

    scripts/civil2hip.py служба.src.txt служба.hip

Руководство: doc/civil-to-hip.ru.md
"""
import collections
import difflib
import functools
import pathlib
import pickle
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
CORPUS = ROOT / "var/orthlib"
CACHE = ROOT / "var/civil2hip.pkl"
DICT = ROOT / "scripts/civil2hip.dict.tsv"

# Единообразие: титла там, где книги колеблются.
UNIFY = [(re.compile(a), b) for a, b in [
    (r"w=би'т", r"_о=би'т"), (r"ми'лость", r"мл\\сть"), (r"ми'лостив", r"мл\\стив"),
    (r"милосе'рд", r"мл\\срд"), (r"спас(е'н|ти)", r"сп~с\1"),
    (r"благ(?=[ое][а-яё'w])", r"бл~г"), (r"блаже'н", r"бл~же'н"),
    (r"преподо'бн", r"прп\\дбн"), (r"моли[\^']тв", r"мл~тв"),
    (r"(?<![а-я])свя'те(?![а-я])", r"ст~е"), (r"(?<![а-я])свят([уы])", r"ст~\1"),
    (r"_о='ч~е", r"_о='тче"), (r"_о='ч~iй", r"_о='тчiй"), (r"о_у=блаж", r"о_у=бл~ж"),
    (r"(?<!ч\\)честн(?=[аыу][`'^]|jь'йш)", r"ч\\стн"), (r"престо'л", r"пр\\сто'л"),
    (r"^предъ$", r"пред\\ъ"), (r"^w='браз", r"_о='браз"), (r"богобо'р", r"бг~обо'р"),
    (r"госпоже`", r"гп\\сже`"),
    (r"^кн~же'н", r"княже'н")]]


@functools.cache
def unify(t):
    for a, b in UNIFY:
        t = a.sub(b, t)
    return t


@functools.cache
def norm(k):
    k = re.sub("[\u0300\u0301]", "", k).lower().replace("ё", "е")
    k = re.sub("([жшщчц])ы", r"\1и", k)
    return re.sub("([жшщч])я", r"\1а", k)


def words(*paths):
    """Абзацы файлов .hip как списки (HIP, гражданское написание)."""
    out = subprocess.run(["go", "run", "./cmd/hipwords", *map(str, paths)], cwd=ROOT,
                         check=True, capture_output=True, text=True).stdout
    para = []
    for line in out.split("\n"):
        if line:
            t, k = line.split("\t")
            para.append((t, norm(k)))
        elif para:
            yield para
            para = []


def lexicon():
    if CACHE.exists():
        return pickle.loads(CACHE.read_bytes())
    tabs = [collections.defaultdict(collections.Counter) for _ in range(4)]
    for para in words(CORPUS):
        for i, (t, k) in enumerate(para):
            if re.search(r"[%\[\]@]", t):
                continue
            t = unify(t.lower())
            l = para[i - 1][1] if i else "^"
            r = para[i + 1][1] if i + 1 < len(para) else "$"
            for tab, key in zip(tabs, (k, (l, k), (k, r), (l, k, r))):
                tab[key][t] += 1
    tabs = [dict(t) for t in tabs]
    CACHE.write_bytes(pickle.dumps(tabs))
    return tabs


def choose(tabs, l, k, r):
    """Варианты написания слова k между l и r, лучший первым: (HIP, вес)."""
    uni = tabs[0].get(k)
    if not uni:
        return []
    total = sum(uni.values())
    score = {t: n / total for t, n in uni.items()}
    for tab, key, w in ((tabs[1], (l, k), 4), (tabs[2], (k, r), 4), (tabs[3], (l, k, r), 12)):
        c = tab.get(key)
        if c:
            n = sum(c.values())
            for t in c:
                score[t] += w * c[t] / (n + 1.5)
    return sorted(score.items(), key=lambda x: -x[1])


def numeral(n):
    u = ["", "а", "в", "г", "д", "_е", "s", "з", "и", "f"]
    t = ["", "_i", "к", "л", "м", "н", "_кс", "_о", "п", "ч"]
    h = ["", "р", "с", "т", "у", "ф", "х", "_пс", "_w", "ц"]
    a, b, c = h[n // 100], t[n // 10 % 10], u[n % 10]
    ls = [x for x in ((a, c, b) if 10 < n % 100 < 20 else (a, b, c)) if x]
    ls[max(0, len(ls) - 2)] += "~"  # титло над предпоследней буквой
    return "".join(ls)


SIGN = re.compile(r"(о_у|_кс|_пс|_[а-яiw]|j[а-яь]|w\\т|.)([=$]?[`'^]?(?:\\с)?)")


def cap(s):
    """Прописная первая буква: (буква с надстрочными, остальное)."""
    m = SIGN.match(s)
    b = m.group(1)
    if b in ("о_у", "w\\т"):
        b = b[0].upper() + b[1:]
    elif b[0] == "_":
        b = "_" + b[1:2].upper() + b[2:]
    else:
        b = b.upper()
    return b + m.group(2), s[m.end():]


# слово, слово[[написание HIP]], число (с наращением), прочее
TOK = re.compile(r"([А-Яа-яЁё]+(?:-[А-Яа-я]+)*)(?:\[\[(.+?)\]\])?|(\d+)(?:-([а-я]+))?|([^\sА-Яа-я\d]+)")


def spell(para, tabs, manual, log):
    """Абзац разметки -> HIP; колебания и неизвестные слова пишутся в log."""
    ms = list(TOK.finditer(para))
    ks = [(i, norm(m.group(1))) for i, m in enumerate(ms) if m.group(1)]
    done = {}
    for j, (i, k) in enumerate(ks):
        if ms[i].group(2):
            done[i] = ms[i].group(2)
            continue
        if k in manual:
            done[i] = manual[k]
            continue
        c = choose(tabs, ks[j - 1][1] if j else "^", k, ks[j + 1][1] if j + 1 < len(ks) else "$")
        if not c:
            done[i] = "?" + k
            log["unknown"].add(k)
            continue
        done[i] = unify(c[0][0])
        if len(c) > 1 and c[1][1] > 0.45 * c[0][1]:
            log["doubt"][i] = c[1][0]
    out, draft = "", ""
    for i, m in enumerate(ms):
        if m.group(1):
            t = done[i]
        elif m.group(3):
            t = numeral(int(m.group(3)))
            if m.group(4):
                t += "-" + m.group(4) + ("ъ" if m.group(4)[-1] in "мх" else "")
        else:
            t = m.group(5)
        sp = para[ms[i - 1].end():m.start()] if i else ""
        out += sp + t
        draft += sp + t + (f"<<{log['doubt'][i]}>>" if i in log["doubt"] else "")
    log["doubt"].clear()
    return out, draft


def render(s):
    """{…} - киноварь; первая буква чёрного текста тоже красная."""
    parts = [(i % 2 == 1, g.strip()) for i, g in enumerate(re.split(r"\{(.*?)\}", s)) if g.strip()]
    out, carried = "", False
    for i, (red, g) in enumerate(parts):
        if carried:
            carried = False
            continue
        sep = " " if out else ""
        if red:
            if not g.startswith("("):
                g = ". ".join("".join(cap(x)) for x in g.split(". "))
            if i + 1 < len(parts):
                a, b = cap(parts[i + 1][1])
                out += f"{sep}%<{g} {a}%>{b}"
                carried = True
            else:
                out += f"{sep}%<{g}%>"
        else:
            a, b = cap(g)
            out += f"{sep}%<{a}%>{b}"
    return out


def wrap(s, width=60):
    lines = [""]
    for t in s.split():
        if lines[-1] and len(lines[-1]) + 1 + len(t) > width:
            lines.append("")
        lines[-1] += (" " if lines[-1] else "") + t
    return "\r\n".join(lines)


def include(path, start, end):
    """@include: готовый славянский текст из книги - от start до end."""
    s = (CORPUS / path).read_bytes().decode("cp1251").replace("\r", "")
    s = s[s.index(start):]
    s = re.sub(r"\s*%?\(с\. \d+\)", "", s[:s.index(end)])
    return [re.sub(r"\s+", " ", x).strip() for x in re.split(r"\n\s*\n", s) if x.strip()]


def unstressed(t):
    v = len(re.findall(r"о_у|j[аеь]|[аеиоуыюяwvi]", re.sub(r"[ьъ]$", "", t.lower())))
    n = len(re.findall(r"['`^]", t))
    return n > 1 or (v > 1 and n == 0 and not re.search(r"[~\\]", t))


def main():
    src, dst = map(pathlib.Path, sys.argv[1:3])
    manual = dict(l.split("\t") for l in DICT.read_text("utf8").split("\n") if "\t" in l)
    tabs = lexicon()
    log = {"unknown": set(), "doubt": {}}
    head, paras, drafts, civil = [], [], [], []
    for line in src.read_text("utf8").split("\n"):
        line = line.strip()
        if not line:
            continue
        if line.startswith("#"):
            head.append(line[1:].strip())
            continue
        if line.startswith("@include "):
            inc = include(*line[len("@include "):].split(" | "))
            paras += inc
            drafts.append(f"@include: {len(inc)} абз.")
            continue
        civil += [norm(x) for m in TOK.finditer(line) if m.group(1) for x in m.group(1).split("-")]
        s, d = spell(line.replace(";", ":").replace("?", ";").replace("…", ":"), tabs, manual, log)
        paras.append(render(s))
        drafts.append(d)
    (ROOT / "var" / (dst.stem + ".draft")).write_text("\n".join(f"{i}\t{d}" for i, d in enumerate(drafts)) + "\n", "utf8")
    if log["unknown"]:
        sys.exit("нет в корпусе (добавьте в scripts/civil2hip.dict.tsv):\n" + " ".join(sorted(log["unknown"])))
    text = "\r\n".join(["<::рус>" + "\r\n".join(head), "", "<::слав>", "",
                        "\r\n\r\n".join(map(wrap, paras)), ""])
    dst.write_bytes(text.encode("cp1251"))

    # Проверка: файл читается обратно и слова совпадают с источником.
    back = [w for w in (p for para in words(dst) for p in para)]
    bad = sorted({t for t, _ in back if unstressed(t)})
    if bad:
        print("ударение:", " ".join(bad))
    got = [x for _, k in back for x in re.findall("[а-я]+", k)]
    for op, i, j, k, l in difflib.SequenceMatcher(None, civil, got, autojunk=False).get_opcodes():
        if op != "equal":
            print("сверка:", " ".join(civil[i:j]) or "-", "=>", " ".join(got[k:l])[:80] or "-")
    print(len(paras), "абзацев ->", dst)


if __name__ == "__main__":
    main()
