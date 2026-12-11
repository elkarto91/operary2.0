"""Generate a local XLSX from the fictional FMCG estate fixture."""
import argparse
import json
from pathlib import Path

from openpyxl import Workbook


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="New .xlsx path outside the repository")
    output = parser.parse_args().output.resolve()
    if output.suffix.lower() != ".xlsx":
        parser.error("Choose an .xlsx output path.")
    if output.exists():
        parser.error("Choose a new output path.")
    if any((parent / ".git").exists() for parent in output.parents):
        parser.error("Save the workbook outside your Git checkout.")

    fixture = Path(__file__).with_name("fmcg_estate.json")
    sheets = json.loads(fixture.read_text(encoding="utf-8"))
    book = Workbook()
    intro = book.active
    intro.title = "START.HERE"
    for line in (
        "Alder & Vale Consumer Goods · Fictional FMCG estate",
        "Import the workbook using the Operary 2.0 local Docker launcher.",
        "Includes 12 sites, 60 areas, 36 equipment records, 144 deployments and 144 same-site relationships.",
        "Sheets beginning with Reference_ are for illustration.",
    ):
        intro.append([line])
    intro.column_dimensions["A"].width = 120
    for name, rows in sheets.items():
        sheet = book.create_sheet(name)
        sheet.freeze_panes = "A2"
        for row in rows:
            sheet.append(row)
    with output.open("xb") as stream:
        book.save(stream)
    print(output)


if __name__ == "__main__":
    main()
