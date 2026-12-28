# files

*In Symfony: VichUploaderBundle.*

This package manages uploaded files. The content of a file is stored in a bucket by
[`storage`](../storage), and a database row describes it.

A `Kind` defines the types and the maximum size that are accepted. An uploaded file is attached to its
record in the transaction that saves the record. Files that remain unattached are removed after a day.

This package does not check permissions. A file is opened by the module that owns it, after the voter of
that module grants access. There is no route that returns a file by its ID alone.

`SaveTo` and `AddFrom` copy the files of the bucket to a folder and back, for `make backup` and `make restore`.

**To add an upload:** declare a `files.Kind` in the module, and call `Upload`, `Attach`, and `Open`, as
[`exports`](../exports) does for spreadsheets.
