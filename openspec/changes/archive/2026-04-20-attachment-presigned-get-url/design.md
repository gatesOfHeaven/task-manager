## Context

`ListConfirmedAttachments` already returns `minio_key` for each row. Both list endpoints loop over the results and build `AttachmentResponse` values — they just never include the key or a derived URL. `storagelib.PresignClient` is already initialised with `MINIO_PUBLIC_ENDPOINT` and used by the presign-upload endpoints, so the infrastructure is in place.

## Goals / Non-Goals

**Goals:**
- Each attachment in a list response includes a presigned GET URL clients can use to download directly from MinIO
- TTL is 1 hour — long enough to survive interrupted sessions, short enough to limit exposure if a URL leaks

**Non-Goals:**
- No proxy download endpoint through the API server
- No per-request TTL configuration
- No changes to the confirm or presign-upload flows

## Decisions

**Presigned GET URL, not a static public URL.**  
Bucket is private; static URLs would require making it public. Presigned URLs keep the bucket locked down and are consistent with how upload URLs already work.

**1 hour TTL.**  
Upload presigns use 15 min (tight deadline). Download URLs need to survive longer sessions — a user opening a task, reading context, then downloading an attachment. 1 hour is a practical balance.

**Generate URLs in the endpoint handler, not in a helper.**  
The presign call is two lines and only happens in list handlers. Abstracting it would add indirection without benefit.

**Treat presign failure as an internal error.**  
If `PresignedGetObject` fails for any attachment, return 500. Returning a partial list with some URLs missing would silently mislead clients.

## Risks / Trade-offs

- **N presign calls per request** — one per attachment. MinIO presigning is local crypto (no network call), so performance impact is negligible.
- **URL expires** — clients that cache the list for >1 hour will get expired URLs. Acceptable: clients should re-fetch the list when needed.
