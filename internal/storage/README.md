# storage

*In Symfony: Flysystem.*

Puts files in an S3 bucket and gets them back. In development that is SeaweedFS,
in a container. In tests it is `Memory`.

`Store` is an interface with four methods, and the only one in the app with two
implementations. Go code tends to write an interface when a second implementation
exists, not before.

Use [`files`](../files), not this: it also records what each file is.
