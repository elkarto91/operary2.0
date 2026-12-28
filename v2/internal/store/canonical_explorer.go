package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
)

// Explorer is a tenant-administration surface, not a site operator or
// release-authority surface. Source import remains the trusted local CLI.
type ExplorerQuery struct {
	Batch, Kind, After, Search, Key, CompareBatch string
	Limit                                         int
}
type ExplorerPage struct {
	Records []json.RawMessage `json:"records"`
	Next    string            `json:"next,omitempty"`
}
type ReferenceReviewInput struct {
	Action           string `json:"action"`
	Reason           string `json:"reason"`
	ExpectedRevision int    `json:"expected_revision"`
}

func explorerAdmin(a Actor) bool {
	for _, role := range a.Roles {
		if role == "tenant_admin" {
			return true
		}
	}
	return false
}
func explorerKey(s string, cap int, required bool) bool {
	return (s != "" || !required) && utf8.ValidString(s) && len(s) <= cap && !strings.ContainsRune(s, 0)
}
func explorerLimit(q ExplorerQuery) (int, error) {
	if q.Limit == 0 {
		return 25, nil
	}
	if q.Limit < 1 || q.Limit > 50 {
		return 0, ErrBadInput
	}
	return q.Limit, nil
}
func explorerRows(ctx context.Context, tx *sql.Tx, limit int, query string, args ...any) (ExplorerPage, error) {
	page := ExplorerPage{Records: []json.RawMessage{}}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	var last string
	for rows.Next() {
		var key string
		var record json.RawMessage
		if err := rows.Scan(&key, &record); err != nil {
			return page, err
		}
		if len(page.Records) == limit {
			page.Next = last
			break
		}
		page.Records = append(page.Records, record)
		last = key
	}
	return page, rows.Err()
}
func explorerBatchExists(ctx context.Context, tx *sql.Tx, tenant, batch string) error {
	var found bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM canonical.explorer_batches WHERE tenant_id=$1 AND batch_key=$2)`, tenant, batch).Scan(&found); err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// CanonicalExplorerRead uses a closed route table; no SQL identifiers or source
// content are interpolated into SQL. All list reads are bounded keyset pages.
func (s *Store) CanonicalExplorerRead(ctx context.Context, p identity.Principal, tenant, resource string, q ExplorerQuery) (any, error) {
	limit, err := explorerLimit(q)
	if err != nil {
		return nil, err
	}
	if !explorerKey(q.Batch, 512, false) || !explorerKey(q.After, 2048, false) || !explorerKey(q.Search, 200, false) || !explorerKey(q.Key, 2048, false) || !explorerKey(q.CompareBatch, 512, false) || !explorerKey(q.Kind, 64, false) {
		return nil, ErrBadInput
	}
	var out any
	err = s.withPrincipal(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !explorerAdmin(a) {
			return ErrUnauthorised
		}
		switch resource {
		case "live":
			// Even for tenant administrators, limit the projection. Imported reference
			// objects are intentionally NOT unioned into this live/domain register.
			out, err = explorerRows(ctx, tx, limit, `SELECT entity_key, jsonb_build_object('entity_key',entity_key,'entity_type',entity_type,'label',label,'site_id',site_id,'lifecycle',lifecycle,'evidence_state',evidence_state,'attributes',CASE WHEN octet_length(attributes::text)<=32768 THEN attributes ELSE NULL END,'attributes_omitted',octet_length(attributes::text)>32768)
    FROM canonical.entities WHERE tenant_id=$1 AND entity_key COLLATE "C">$2
    AND ($3='' OR strpos(lower(label),lower($3))>0 OR strpos(lower(entity_key),lower($3))>0)
    AND ($4='' OR entity_type=$4) ORDER BY entity_key COLLATE "C" LIMIT $5`, tenant, q.After, q.Search, q.Kind, limit+1)
		case "batches":
			out, err = explorerRows(ctx, tx, limit, `SELECT b.batch_key,(to_jsonb(b)-'tenant_id')||jsonb_build_object(
    'source_count',(SELECT count(*) FROM canonical.explorer_sources v WHERE v.tenant_id=b.tenant_id AND v.batch_key=b.batch_key),
    'entity_count',(SELECT count(*) FROM canonical.explorer_records r WHERE r.tenant_id=b.tenant_id AND r.batch_key=b.batch_key AND kind='entity'),
    'relationship_count',(SELECT count(*) FROM canonical.explorer_records r WHERE r.tenant_id=b.tenant_id AND r.batch_key=b.batch_key AND kind='relationship'),
    'review_revision',COALESCE((SELECT max(revision) FROM canonical.reference_review_receipts v WHERE v.tenant_id=b.tenant_id AND v.batch_key=b.batch_key),0))
    FROM canonical.explorer_batches b WHERE b.tenant_id=$1 AND b.batch_key COLLATE "C">$2
    AND ($3='' OR strpos(lower(b.batch_key),lower($3))>0) AND ($4='' OR b.batch_key=$4)
    ORDER BY b.batch_key COLLATE "C" LIMIT $5`, tenant, q.After, q.Search, q.Key, limit+1)
		case "sources", "records", "reviews", "record", "compare":
			if !explorerKey(q.Batch, 128, true) {
				return ErrBadInput
			}
			if err := explorerBatchExists(ctx, tx, tenant, q.Batch); err != nil {
				return err
			}
			switch resource {
			case "sources":
				out, err = explorerRows(ctx, tx, limit, `SELECT source_id,to_jsonb(s)-'tenant_id' FROM canonical.explorer_sources s
     WHERE tenant_id=$1 AND batch_key=$2 AND source_id COLLATE "C">$3 ORDER BY source_id COLLATE "C" LIMIT $4`, tenant, q.Batch, q.After, limit+1)
			case "records":
				if q.Kind != "entity" && q.Kind != "relationship" {
					return ErrBadInput
				}
				out, err = explorerRows(ctx, tx, limit, `SELECT record_key,jsonb_build_object('record_key',record_key,'record_type',record_type,'label',label,
     'source_id',source_id,'source_record_key',source_record_key,'source_locator',source_locator,'kind',kind)
     FROM canonical.explorer_records WHERE tenant_id=$1 AND batch_key=$2 AND kind=$3 AND record_key COLLATE "C">$4
     AND ($5='' OR strpos(lower(label),lower($5))>0 OR strpos(lower(record_key),lower($5))>0 OR strpos(lower(source_record_key),lower($5))>0)
     ORDER BY record_key COLLATE "C" LIMIT $6`, tenant, q.Batch, q.Kind, q.After, q.Search, limit+1)
			case "reviews":
				// Revision cursor is an ordinary zero-padded numeric key.
				if q.After != "" && (len(q.After) != 10 || strings.Trim(q.After, "0123456789") != "") {
					return ErrBadInput
				}
				out, err = explorerRows(ctx, tx, limit, `SELECT lpad(revision::text,10,'0'),to_jsonb(r)-'tenant_id'
     FROM canonical.reference_review_receipts r WHERE tenant_id=$1 AND batch_key=$2
     AND lpad(revision::text,10,'0')>$3 ORDER BY revision LIMIT $4`, tenant, q.Batch, q.After, limit+1)
			case "record", "compare":
				if (q.Kind != "entity" && q.Kind != "relationship") || !explorerKey(q.Key, 2048, true) {
					return ErrBadInput
				}
				var left json.RawMessage
				err = tx.QueryRowContext(ctx, `SELECT (to_jsonb(r)-'tenant_id')||jsonb_build_object('source',to_jsonb(s)-'tenant_id')
     FROM canonical.explorer_records r JOIN canonical.explorer_sources s USING(tenant_id,batch_key,source_id)
     WHERE r.tenant_id=$1 AND r.batch_key=$2 AND r.kind=$3 AND r.record_key=$4`, tenant, q.Batch, q.Kind, q.Key).Scan(&left)
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				if err != nil {
					return err
				}
				if resource == "record" {
					out = left
					break
				}
				if !explorerKey(q.CompareBatch, 128, true) || q.CompareBatch == q.Batch {
					return ErrBadInput
				}
				if err = explorerBatchExists(ctx, tx, tenant, q.CompareBatch); err != nil {
					return err
				}
				var right json.RawMessage
				// Only an exact stable key, source ID and publisher record key under the same
				// source URL qualifies as a comparison candidate. Never infer by label.
				err = tx.QueryRowContext(ctx, `SELECT (to_jsonb(r)-'tenant_id')||jsonb_build_object('source',to_jsonb(s)-'tenant_id')
     FROM canonical.explorer_records r JOIN canonical.explorer_sources s USING(tenant_id,batch_key,source_id)
     JOIN canonical.explorer_records l ON l.tenant_id=r.tenant_id AND l.kind=r.kind AND l.record_key=r.record_key AND l.source_id=r.source_id AND l.source_record_key=r.source_record_key
     JOIN canonical.explorer_sources ls ON ls.tenant_id=l.tenant_id AND ls.batch_key=l.batch_key AND ls.source_id=l.source_id AND ls.url=s.url
     WHERE r.tenant_id=$1 AND l.batch_key=$2 AND r.batch_key=$3 AND r.kind=$4 AND r.record_key=$5`, tenant, q.Batch, q.CompareBatch, q.Kind, q.Key).Scan(&right)
				if errors.Is(err, sql.ErrNoRows) {
					out = map[string]any{"match": "unresolved", "left": left, "right": nil}
					return nil
				}
				if err != nil {
					return err
				}
				out = map[string]any{"match": "exact_source_identity", "left": left, "right": right}
			}
		default:
			return ErrBadInput
		}
		return err
	})
	return out, err
}

func (s *Store) CanonicalReferenceReview(ctx context.Context, p identity.Principal, tenant, batch string, in ReferenceReviewInput) (json.RawMessage, error) {
	if !explorerKey(batch, 128, true) || !explorerKey(in.Reason, 1000, true) || len(strings.TrimSpace(in.Reason)) < 5 || in.ExpectedRevision < 0 || in.ExpectedRevision >= 2147483647 || (in.Action != "acknowledge_reference" && in.Action != "flag_for_correction") {
		return nil, ErrBadInput
	}
	var out json.RawMessage
	err := s.withPrincipalWrite(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !explorerAdmin(a) {
			return ErrUnauthorised
		}
		if err := explorerBatchExists(ctx, tx, tenant, batch); err != nil {
			return err
		}
		// Serialise review revisions; the import batch itself is immutable.
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("reference-review:%s:%s", tenant, batch)); err != nil {
			return err
		}
		var revision int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(max(revision),0) FROM canonical.reference_review_receipts WHERE tenant_id=$1 AND batch_key=$2`, tenant, batch).Scan(&revision); err != nil {
			return err
		}
		if revision != in.ExpectedRevision {
			return ErrVersionConflict
		}
		return tx.QueryRowContext(ctx, `INSERT INTO canonical.reference_review_receipts(tenant_id,batch_key,revision,reviewer_id,action,reason)
   VALUES($1,$2,$3,$4,$5,$6)
   RETURNING jsonb_build_object('batch_key',batch_key,'revision',revision,'receipt_id',receipt_id,'reviewer_id',reviewer_id,'action',action,'reason',reason,'recorded_at',recorded_at)`,
			tenant, batch, revision+1, a.ID, in.Action, strings.TrimSpace(in.Reason)).Scan(&out)
	})
	return out, err
}
