#!/usr/bin/env python3
"""Regenerates the CSV fixtures from the care service's sample workbooks.

Usage: python3 -I gen_csv.py   (standard library only)

The output imitates what German Excel writes for "CSV (Trennzeichen-getrennt)"
(Windows-1252) and "CSV UTF-8 (durch Trennzeichen getrennt)" (UTF-8 with BOM):
semicolon delimiter, CRLF line ends, fields quoted only when needed, numbers as
displayed (decimal comma, thousands dot for number format 4).
"""
import re
import zipfile
import xml.etree.ElementTree as ET
from pathlib import Path

HERE = Path(__file__).resolve().parent
# Workbook -> {sheet: file stem}. The second workbook adds the care demand
# columns "Besuchsrhythmus" and "Dauer je Besuch (Minuten)" to the clients.
SOURCES = {
    "matthias-testdaten.xlsx": {"Kunden": "kunden", "Mitarbeiterinnen": "mitarbeiterinnen"},
    "matthias-testdaten-besuchsrhythmus.xlsx": {"Kunden": "kunden-besuchsrhythmus"},
}
NS = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main",
      "r": "http://schemas.openxmlformats.org/officeDocument/2006/relationships"}


def column_index(ref):
    letters = re.match(r"[A-Z]+", ref).group(0)
    n = 0
    for ch in letters:
        n = n * 26 + ord(ch) - 64
    return n - 1


def number_format4(raw):
    """Excel number format 4 (#,##0.00) as shown in a German Excel."""
    value = round(float(raw) + 1e-9, 2)
    whole, frac = f"{value:.2f}".split(".")
    groups = []
    while len(whole) > 3:
        groups.insert(0, whole[-3:])
        whole = whole[:-3]
    groups.insert(0, whole)
    return ".".join(groups) + "," + frac


def read_workbook(path):
    with zipfile.ZipFile(path) as z:
        shared = []
        for si in ET.fromstring(z.read("xl/sharedStrings.xml")).findall("m:si", NS):
            shared.append("".join(t.text or "" for t in si.iter(f"{{{NS['m']}}}t")))
        styles = ET.fromstring(z.read("xl/styles.xml"))
        formats = [int(xf.get("numFmtId", "0")) for xf in styles.find("m:cellXfs", NS)]
        workbook = ET.fromstring(z.read("xl/workbook.xml"))
        rels = {r.get("Id"): r.get("Target") for r in ET.fromstring(z.read("xl/_rels/workbook.xml.rels"))}
        out = {}
        for sheet in workbook.find("m:sheets", NS):
            rid = sheet.get(f"{{{NS['r']}}}id")
            root = ET.fromstring(z.read("xl/" + rels[rid].lstrip("/").removeprefix("xl/")))
            rows = []
            for row in root.find("m:sheetData", NS):
                values = {}
                for cell in row:
                    v = cell.find("m:v", NS)
                    if v is None:
                        continue
                    if cell.get("t") == "s":
                        text = shared[int(v.text)]
                    elif formats[int(cell.get("s", "0"))] == 4:
                        text = number_format4(v.text)
                    else:
                        text = v.text
                    values[column_index(cell.get("r"))] = text
                width = max(values) + 1 if values else 0
                rows.append([values.get(i, "") for i in range(width)])
            out[sheet.get("name")] = rows
    return out


def csv_text(rows):
    width = max(len(r) for r in rows)
    lines = []
    for row in rows:
        fields = []
        for value in row + [""] * (width - len(row)):
            if any(c in value for c in ';"\r\n'):
                value = '"' + value.replace('"', '""') + '"'
            fields.append(value)
        lines.append(";".join(fields))
    return "\r\n".join(lines) + "\r\n"


def main():
    for source, sheets in SOURCES.items():
        book = read_workbook(HERE / source)
        for sheet, stem in sheets.items():
            text = csv_text(book[sheet])
            (HERE / f"{stem}-windows1252.csv").write_bytes(text.encode("cp1252"))
            (HERE / f"{stem}-utf8-bom.csv").write_bytes(b"\xef\xbb\xbf" + text.encode("utf-8"))
            print(source, sheet, len(book[sheet]) - 1, "Datenzeilen")


if __name__ == "__main__":
    main()
