-- name: PublishConsentDocument :one
INSERT INTO consent_documents (kind, version, locale, title, body_md, effective_at, published_by)
VALUES (
    $1,
    COALESCE((SELECT MAX(version) FROM consent_documents cd WHERE cd.kind = $1 AND cd.locale = $2), 0) + 1,
    $2,
    $3,
    $4,
    now(),
    $5
)
RETURNING id, kind, version, locale, title, body_md, effective_at, published_at, published_by;

-- name: GetLatestConsentDocuments :many
SELECT DISTINCT ON (kind, locale) id, kind, version, locale, title, body_md, effective_at, published_at, published_by
FROM consent_documents
WHERE ($1::text = '' OR kind = $1)
  AND ($2::text = '' OR locale = $2)
ORDER BY kind, locale, version DESC;

-- name: GetConsentDocumentByID :one
SELECT id, kind, version, locale, title, body_md, effective_at, published_at, published_by
FROM consent_documents
WHERE id = $1;

-- name: RecordConsentAcceptance :one
INSERT INTO consent_records (user_id, document_id, ip_hash)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, document_id) DO UPDATE
SET accepted_at = now(), withdrawn_at = NULL
RETURNING id, user_id, document_id, accepted_at, ip_hash, withdrawn_at;

-- name: ListUserActiveConsentRecords :many
SELECT cr.id, cr.user_id, cr.document_id, cr.accepted_at, cr.ip_hash, cr.withdrawn_at,
       cd.kind, cd.version, cd.locale
FROM consent_records cr
JOIN consent_documents cd ON cd.id = cr.document_id
WHERE cr.user_id = $1 AND cr.withdrawn_at IS NULL;
