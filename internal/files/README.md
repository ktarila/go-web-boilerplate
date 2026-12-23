# files

*In Symfony: VichUploaderBundle.*

Uploads. The bytes go to a bucket ([`storage`](../storage)), and a row says what
each one is.

A `Kind` says what is accepted: which types, and how large. An upload waits until
the record it belongs to is saved, which attaches it in the same transaction.
Anything left over is swept away after a day.

This package asks nobody's permission. The module that owns a file opens it, once
its own voter agrees. No address serves a file by id alone.

**To add an upload:** declare a `files.Kind` in your module, and call `Upload`,
`Attach` and `Open` as [`cms`](../cms) does for pictures.
