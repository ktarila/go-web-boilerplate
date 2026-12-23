# xlsx

*In Symfony: PhpSpreadsheet, a very small part of it.*

Writes an Excel file: one sheet of text with a bold first row. Rows are written as
they come, so a large file never has to fit in memory.

Use it through [`exports`](../exports). If you need formulas, colours or several
sheets, bring in `github.com/xuri/excelize/v2` instead.
