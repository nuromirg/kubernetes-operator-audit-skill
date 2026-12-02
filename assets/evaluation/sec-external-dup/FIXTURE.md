# Fixture: sec-external-dup

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Bucket` operator provisions one external object-storage
  bucket per `Bucket` CR by calling a cloud storage API. The external bucket's ID is
  meant to be recorded in `status.BucketID` so the operator never creates a second
  bucket for the same CR. A finalizer `storage.example.com/bucket` is used to delete
  the external bucket on CR deletion.
- **Assume correct**: RBAC, ownership, status subresource wiring, logging, the external
  client construction, and the deletion/cleanup path are all correct. The external API
  client (`r.Storage`) behaves as documented. Only the create/persist ordering in the
  non-delete reconcile path is under scrutiny.
- **Under test**: the operator provisions the external bucket without first checking
  whether one already exists, does not persist the returned identifier before an error
  can abort the reconcile, and registers its cleanup hook only after the external
  object is already live.
