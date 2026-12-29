# files

*In Symfony: VichUploaderBundle.*

This package manages uploaded files. The content of a file is stored in a bucket by
[`storage`](../storage), and a database row describes it.

A `Kind` defines the types and the maximum size that are accepted. An uploaded file is attached to its
record in the transaction that saves the record. Files that remain unattached are removed after a day.

This package does not check permissions. A file is opened by the module that owns it, after the voter of
that module grants access. There is no route that returns a file by its ID alone.

`SaveTo` and `AddFrom` copy the files of the bucket to a folder and back, for `make backup` and `make restore`.

**To add files to a new feature:** use a field of the type `files` in
[`make feature`](../../docs/new-feature.md#files-on-a-record).

**To add files to a record by hand:**

1. Add a column to the table: `photos jsonb NOT NULL DEFAULT '[]'`.
2. Declare a `files.Kind` in the module, with the types and the size that are accepted.
3. Write an action that calls `Upload`, for the users who may add a file.
4. When the record is saved, call `Keep` in the same transaction, and store what it returns in the column. `Keep` attaches
   new files and removes those that were left out. `Kept` reads the column.
5. Call `RemoveAll` when the record is deleted.
6. Write an action that checks who may see the record, and then calls `OpenOf`.

In the React app, `FilesField` is the field of the form, and `FileLinks` shows the files to download. For a file that a job
makes, `Attach` and `Open` are enough, as in [`exports`](../exports).
