# xlsx

*In Symfony: a small part of PhpSpreadsheet.*

This package writes an Excel file that contains one sheet of text with a bold first row. The rows are written one at a time, so a
large file does not have to be held in memory.

To read one, see [`filereader`](../filereader/README.md).

It is used through [`exports`](../exports). If formulas, colours, or several sheets are needed, `github.com/xuri/excelize/v2` may be
more suitable.
