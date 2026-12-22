#!/usr/bin/env python3
"""Write the document a Russian reader corrects: every Russian text of the app and the server
pages beside its English original. Needs python-docx. Usage: make-ru-review.py OUTPUT.docx"""
import json, pathlib, re, subprocess, sys
from docx import Document
from docx.enum.section import WD_ORIENT
from docx.shared import Pt, Cm
from docx.oxml.ns import qn
from docx.oxml import OxmlElement

ROOT = pathlib.Path(__file__).resolve().parent.parent


def page(name):
    """The RU and EN dictionaries written inside a web page."""
    s = (ROOT / "web" / name).read_text()
    src = "".join(re.search(r"^const %s=\{.*\};$" % n, s, re.M).group(0) for n in ("RU", "EN"))
    ru, en = json.loads(subprocess.check_output(["node", "-e", src + "console.log(JSON.stringify([RU,EN]))"]))
    return [(en.get(k, k), v) for k, v in ru.items()]


def inline():
    """Russian sentences written directly in the Go pages."""
    out = []
    for f in sorted((ROOT / "internal").rglob("*.go")):
        if f.name.endswith("_test.go"):
            continue
        for line in f.read_text().splitlines():
            for m in re.findall(r"[А-Яа-яЁё][А-Яа-яЁё0-9 ,.:;!?()«»—’'-]*", line):
                if len(m.strip()) > 2:
                    out.append(("(%s)" % f.name, m.strip()))
    return list(dict.fromkeys(out))


sections = [
    ("Приложение", list(json.loads((ROOT / "web/i18n/ru.json").read_text()).items())),
    ("Сообщения об ошибках (%s — подставляемое значение, не меняйте)", list(json.loads((ROOT / "web/i18n/errors.ru.json").read_text()).items())),
    ("Страница администрирования", page("admin.html")),
    ("Страница запроса доступа", page("request.html")),
    ("Страницы сервера (вход, список проектов, отказ в доступе)", inline()),
]

doc = Document()
sec = doc.sections[0]
sec.orientation = WD_ORIENT.LANDSCAPE
sec.page_width, sec.page_height = Cm(29.7), Cm(21)
sec.left_margin = sec.right_margin = sec.top_margin = sec.bottom_margin = Cm(1.5)
doc.styles["Normal"].font.size = Pt(10)
doc.add_heading("ConfigMagic: проверка русского перевода", 0)
for p in (
    "ConfigMagic — программа для документирования конфигурации (где что лежит, но никогда сами пароли). Она построена поверх системы контроля версий Fossil. Ниже все русские тексты программы и страниц сервера рядом с английским оригиналом.",
    "Что проверить: ошибки, неестественные обороты, единые термины (проект, репозиторий, токен, синхронизация, вход), вежливое обращение на «вы», длину надписей на кнопках.",
    "Как отвечать: впишите исправленный вариант в столбец «Правка». Если всё хорошо, оставьте ячейку пустой. Не переводите названия (ConfigMagic, Fossil, Keycloak), команды (configmagic login), адреса и метки %s, %d, %v. Общие замечания можно написать в конце.",
):
    doc.add_paragraph(p)
for title, rows in sections:
    doc.add_heading(title, 1)
    t = doc.add_table(rows=1, cols=4)
    t.style = "Light Grid Accent 1"
    header = OxmlElement("w:tblHeader")
    t.rows[0]._tr.get_or_add_trPr().append(header)
    widths = (Cm(1), Cm(8.7), Cm(8.7), Cm(8.3))
    for i, row in enumerate([("№", "Английский", "Русский", "Правка")] + [(str(n), e, r, "") for n, (e, r) in enumerate(rows, 1)]):
        cells = t.rows[0].cells if i == 0 else t.add_row().cells
        for c, w, v in zip(cells, widths, row):
            c.width, c.text = w, v
doc.add_heading("Общие замечания", 1)
doc.add_paragraph("")
doc.save(sys.argv[1])
print(sum(len(r) for _, r in sections), "texts")
