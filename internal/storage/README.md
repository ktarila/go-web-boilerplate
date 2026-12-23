# storage

*In Symfony: Flysystem.*

This package stores files in an S3 bucket and retrieves them. SeaweedFS is used during development, and `Memory` is used in
tests.

`Store` is an interface with four methods. It exists because there are two implementations. In Go, it is common to add an
interface when a second implementation is needed.

Modules should use [`files`](../files), which also records information about each file.
