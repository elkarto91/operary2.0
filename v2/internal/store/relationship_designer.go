package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/lib/pq"
)

type DesignerProperty struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Required bool   `json:"required"`
}
type DesignerTypeInput struct {
	Kind             string             `json:"kind"`
	Code             string             `json:"code"`
	Label            string             `json:"label"`
	Description      string             `json:"description"`
	BaseEntityType   string             `json:"base_entity_type"`
	FromEntityType   string             `json:"from_entity_type"`
	ToEntityType     string             `json:"to_entity_type"`
	PropertySchema   []DesignerProperty `json:"property_schema"`
	ExpectedRevision int                `json:"expected_revision"`
}
type DesignerRelationshipInput struct {
	TypeCode         string          `json:"type_code"`
	TypeRevision     int             `json:"type_revision"`
	FromKey          string          `json:"from_key"`
	ToKey            string          `json:"to_key"`
	Direction        string          `json:"direction"`
	DesignState      string          `json:"design_state"`
	Purpose          string          `json:"purpose"`
	Protocol         string          `json:"protocol"`
	Payload          string          `json:"payload"`
	Frequency        string          `json:"frequency"`
	SecurityBoundary string          `json:"security_boundary"`
	OwnerRef         string          `json:"owner_ref"`
	EvidenceRef      string          `json:"evidence_ref"`
	ValidFrom        *time.Time      `json:"valid_from"`
	ValidUntil       *time.Time      `json:"valid_until"`
	Properties       json.RawMessage `json:"properties"`
}
type DesignerClassificationInput struct {
	TypeCode     string          `json:"type_code"`
	TypeRevision int             `json:"type_revision"`
	EntityKey    string          `json:"entity_key"`
	EvidenceRef  string          `json:"evidence_ref"`
	Properties   json.RawMessage `json:"properties"`
}
type DesignerEndpoint struct {
	EntityKey     string  `json:"entity_key"`
	EntityType    string  `json:"entity_type"`
	Label         string  `json:"label"`
	SiteID        *string `json:"site_id"`
	Lifecycle     *string `json:"lifecycle"`
	EvidenceState *string `json:"evidence_state"`
}
type DesignerEndpointPage struct {
	Items      []DesignerEndpoint `json:"items"`
	Partial    bool               `json:"partial"`
	NextCursor string             `json:"next_cursor"`
}

var designerTypeCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,63}$`)
var designerPropertyKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,47}$`)
var designerBaseKinds = map[string]bool{
	"site": true, "industry": true, "organisation": true, "level": true, "unit": true, "area": true, "equipment": true,
	"product": true, "deployment": true, "case": true, "event": true, "architecture_node": true,
}

func boundedDesignerText(s string, min, max int) bool {
	return len(strings.TrimSpace(s)) >= min && len(s) <= max && !strings.ContainsRune(s, 0)
}
func validateDesignerType(in DesignerTypeInput) bool {
	if !designerTypeCode.MatchString(in.Code) || !boundedDesignerText(in.Label, 1, 160) ||
		!boundedDesignerText(in.Description, 0, 1000) || in.ExpectedRevision < 0 || in.ExpectedRevision >= 1000000 || len(in.PropertySchema) > 24 {
		return false
	}
	if in.Kind == "entity" {
		if !designerBaseKinds[in.BaseEntityType] || in.FromEntityType != "" || in.ToEntityType != "" {
			return false
		}
	} else if in.Kind == "relationship" {
		if in.BaseEntityType != "" || (!designerBaseKinds[in.FromEntityType] && in.FromEntityType != "any") || (!designerBaseKinds[in.ToEntityType] && in.ToEntityType != "any") {
			return false
		}
	} else {
		return false
	}
	seen := map[string]bool{}
	for _, p := range in.PropertySchema {
		if !designerPropertyKey.MatchString(p.Key) || seen[p.Key] || !boundedDesignerText(p.Label, 1, 100) ||
			(p.Kind != "text" && p.Kind != "number" && p.Kind != "boolean") {
			return false
		}
		seen[p.Key] = true
	}
	return true
}
func normalizeDesignerProperties(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "{}", true
	}
	if len(raw) > 12000 {
		return "", false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return "", false
	}
	return string(raw), true
}
func validateDesignerRelationship(in DesignerRelationshipInput) bool {
	return designerTypeCode.MatchString(in.TypeCode) && in.TypeRevision > 0 &&
		boundedDesignerText(in.FromKey, 1, 512) && boundedDesignerText(in.ToKey, 1, 512) && in.FromKey != in.ToKey &&
		(in.Direction == "directed" || in.Direction == "bidirectional") &&
		(in.DesignState == "as_is_claim" || in.DesignState == "transition" || in.DesignState == "target") &&
		boundedDesignerText(in.Purpose, 1, 500) && boundedDesignerText(in.Protocol, 0, 160) &&
		boundedDesignerText(in.Payload, 0, 1000) && boundedDesignerText(in.Frequency, 0, 200) &&
		boundedDesignerText(in.SecurityBoundary, 0, 500) && boundedDesignerText(in.OwnerRef, 0, 200) &&
		boundedDesignerText(in.EvidenceRef, 0, 500) &&
		(in.ValidUntil == nil || in.ValidFrom == nil || in.ValidUntil.After(*in.ValidFrom))
}
func designerInsertError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch string(pqErr.Code) {
		case "23503", "23514", "23502", "22001", "22023", "22P02":
			return ErrBadInput
		case "23505":
			return ErrVersionConflict
		}
	}
	return err
}

// The service intentionally uses tenant-admin authorization, rather than site
// roles: type definitions and relationship proposals can span sites.
func (s *Store) DesignerWorkspace(ctx context.Context, p identity.Principal, tenant string) (json.RawMessage, error) {
	var result json.RawMessage
	err := s.withPrincipal(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		return tx.QueryRowContext(ctx, `
WITH types AS (
 SELECT DISTINCT ON(kind,code) *
 FROM canonical.designer_types WHERE tenant_id=$1
 ORDER BY kind,code,revision DESC
), latest_types AS(
 SELECT * FROM types ORDER BY kind,code LIMIT 201
), rel AS(
 SELECT r.*,EXISTS(SELECT 1 FROM canonical.entities e WHERE e.tenant_id=r.tenant_id AND e.entity_key=r.from_key) AS from_visible,
 EXISTS(SELECT 1 FROM canonical.entities e WHERE e.tenant_id=r.tenant_id AND e.entity_key=r.to_key) AS to_visible
 FROM (SELECT * FROM canonical.relationship_candidates WHERE tenant_id=$1 ORDER BY created_at DESC,id DESC LIMIT 101) r
), cls AS(
 SELECT c.*,EXISTS(SELECT 1 FROM canonical.entities e WHERE e.tenant_id=c.tenant_id AND e.entity_key=c.entity_key) AS entity_visible
 FROM (SELECT * FROM canonical.entity_classification_candidates WHERE tenant_id=$1 ORDER BY created_at DESC,id DESC LIMIT 101) c
)
SELECT jsonb_build_object(
 'types',COALESCE((SELECT jsonb_agg(to_jsonb(x)-'tenant_id' ORDER BY kind,code) FROM (SELECT * FROM latest_types ORDER BY kind,code LIMIT 200) x),'[]'),
 'types_partial',(SELECT count(*)>200 FROM latest_types),
 'relationships',COALESCE((SELECT jsonb_agg(to_jsonb(x)-'tenant_id' ORDER BY created_at DESC,id DESC) FROM (SELECT * FROM rel ORDER BY created_at DESC,id DESC LIMIT 100) x),'[]'),
 'relationships_partial',(SELECT count(*)>100 FROM rel),
 'classifications',COALESCE((SELECT jsonb_agg(to_jsonb(x)-'tenant_id' ORDER BY created_at DESC,id DESC) FROM (SELECT * FROM cls ORDER BY created_at DESC,id DESC LIMIT 100) x),'[]'),
 'classifications_partial',(SELECT count(*)>100 FROM cls)
)`, tenant).Scan(&result)
	})
	return result, err
}
func (s *Store) DesignerEndpoints(ctx context.Context, p identity.Principal, tenant, query, kind, after string) (DesignerEndpointPage, error) {
	out := DesignerEndpointPage{Items: []DesignerEndpoint{}}
	if !boundedDesignerText(query, 0, 120) || !boundedDesignerText(after, 0, 512) || (kind != "" && !designerBaseKinds[kind]) {
		return out, ErrBadInput
	}
	query = strings.TrimSpace(query)
	err := s.withPrincipal(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		rows, err := tx.QueryContext(ctx, `
 SELECT entity_key,entity_type,label,site_id::text,lifecycle,evidence_state FROM canonical.entities
 WHERE tenant_id=$1 AND ($2='' OR strpos(lower(label),lower($2))>0 OR strpos(lower(entity_key),lower($2))>0)
 AND ($3='' OR entity_type=$3) AND entity_key>$4
 ORDER BY entity_key LIMIT 101`, tenant, query, kind, after)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e DesignerEndpoint
			if err = rows.Scan(&e.EntityKey, &e.EntityType, &e.Label, &e.SiteID, &e.Lifecycle, &e.EvidenceState); err != nil {
				return err
			}
			out.Items = append(out.Items, e)
		}
		return rows.Err()
	})
	if len(out.Items) > 100 {
		out.Partial = true
		out.Items = out.Items[:100]
		out.NextCursor = out.Items[99].EntityKey
	}
	return out, err
}
func (s *Store) CreateDesignerType(ctx context.Context, p identity.Principal, tenant string, in DesignerTypeInput) (json.RawMessage, error) {
	var result json.RawMessage
	in.Code = strings.TrimSpace(in.Code)
	in.Label = strings.TrimSpace(in.Label)
	if !validateDesignerType(in) {
		return nil, ErrBadInput
	}
	if in.PropertySchema == nil {
		in.PropertySchema = []DesignerProperty{}
	}
	schema, err := json.Marshal(in.PropertySchema)
	if err != nil {
		return nil, ErrBadInput
	}
	err = s.withPrincipalWrite(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		var revision int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(max(revision),0) FROM canonical.designer_types WHERE tenant_id=$1 AND kind=$2 AND code=$3`, tenant, in.Kind, in.Code).Scan(&revision); err != nil {
			return err
		}
		if revision != in.ExpectedRevision {
			return ErrVersionConflict
		}
		// The unique composite revision key rejects concurrent conflicting revisions.
		return designerInsertError(tx.QueryRowContext(ctx, `
INSERT INTO canonical.designer_types(tenant_id,kind,code,revision,label,description,base_entity_type,from_entity_type,to_entity_type,property_schema,created_by)
 VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),$10::jsonb,$11)
 RETURNING to_jsonb(designer_types)-'tenant_id'`, tenant, in.Kind, in.Code, revision+1, in.Label, in.Description, in.BaseEntityType, in.FromEntityType, in.ToEntityType, string(schema), a.ID).Scan(&result))
	})
	return result, err
}
func (s *Store) CreateDesignerRelationship(ctx context.Context, p identity.Principal, tenant string, in DesignerRelationshipInput) (json.RawMessage, error) {
	var result json.RawMessage
	if !validateDesignerRelationship(in) {
		return nil, ErrBadInput
	}
	props, ok := normalizeDesignerProperties(in.Properties)
	if !ok {
		return nil, ErrBadInput
	}
	err := s.withPrincipalWrite(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		return designerInsertError(tx.QueryRowContext(ctx, `
 INSERT INTO canonical.relationship_candidates(tenant_id,type_code,type_revision,from_key,to_key,direction,design_state,purpose,protocol,payload,frequency,security_boundary,owner_ref,evidence_ref,valid_from,valid_until,properties,created_by)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17::jsonb,$18)
 RETURNING to_jsonb(relationship_candidates)-'tenant_id'`,
			tenant, in.TypeCode, in.TypeRevision, in.FromKey, in.ToKey, in.Direction, in.DesignState, in.Purpose, in.Protocol, in.Payload, in.Frequency, in.SecurityBoundary, in.OwnerRef, in.EvidenceRef, in.ValidFrom, in.ValidUntil, props, a.ID).Scan(&result))
	})
	return result, err
}
func (s *Store) CreateDesignerClassification(ctx context.Context, p identity.Principal, tenant string, in DesignerClassificationInput) (json.RawMessage, error) {
	var result json.RawMessage
	if !designerTypeCode.MatchString(in.TypeCode) || in.TypeRevision <= 0 || !boundedDesignerText(in.EntityKey, 1, 512) || !boundedDesignerText(in.EvidenceRef, 0, 500) {
		return nil, ErrBadInput
	}
	props, ok := normalizeDesignerProperties(in.Properties)
	if !ok {
		return nil, ErrBadInput
	}
	err := s.withPrincipalWrite(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		return designerInsertError(tx.QueryRowContext(ctx, `
 INSERT INTO canonical.entity_classification_candidates(tenant_id,type_code,type_revision,entity_key,evidence_ref,properties,created_by)
 VALUES($1,$2,$3,$4,$5,$6::jsonb,$7)
 RETURNING to_jsonb(entity_classification_candidates)-'tenant_id'`, tenant, in.TypeCode, in.TypeRevision, in.EntityKey, in.EvidenceRef, props, a.ID).Scan(&result))
	})
	return result, err
}
