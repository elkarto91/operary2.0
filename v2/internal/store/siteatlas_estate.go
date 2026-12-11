package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
)

type EstateEntryInput struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	IndustryID     string  `json:"industry_id"`
	OrganisationID string  `json:"organisation_id"`
	LevelID        string  `json:"level_id"`
	ParentID       *string `json:"parent_id"`
}

type EstateSiteInput struct {
	OrganisationID string  `json:"organisation_id"`
	UnitID         *string `json:"unit_id"`
}

type EstateEntryResult struct {
	ID string `json:"id"`
}

func (s *Store) Estate(ctx context.Context, principal identity.Principal, tenant string) (json.RawMessage, error) {
	var result json.RawMessage
	err := s.withPrincipal(ctx, principal, tenant, func(tx *sql.Tx, actor Actor) error {
		if !isAdmin(actor) {
			return ErrUnauthorised
		}
		// Read the register and its derived counts from the same database snapshot.
		return tx.QueryRowContext(ctx, `
		SELECT jsonb_build_object(
			'industries', COALESCE((
				SELECT jsonb_agg(to_jsonb(i) - 'tenant_id' ORDER BY i.code)
				FROM siteatlas.estate_industries i WHERE i.tenant_id = $1
			), '[]'::jsonb),
			'organisations', COALESCE((
				SELECT jsonb_agg(to_jsonb(o) - 'tenant_id' ORDER BY o.code)
				FROM (
					SELECT org.*, (
						SELECT count(*) FROM siteatlas.estate_site_assignments a
						WHERE a.tenant_id = org.tenant_id AND a.organisation_id = org.id
					) AS site_count
					FROM siteatlas.estate_organisations org WHERE org.tenant_id = $1
				) o
			), '[]'::jsonb),
			'levels', COALESCE((
				SELECT jsonb_agg(to_jsonb(l) - 'tenant_id' ORDER BY l.code)
				FROM siteatlas.estate_levels l WHERE l.tenant_id = $1
			), '[]'::jsonb),
			'units', COALESCE((
				SELECT jsonb_agg(to_jsonb(u) - 'tenant_id' ORDER BY u.code)
				FROM siteatlas.estate_units u WHERE u.tenant_id = $1
			), '[]'::jsonb),
			'sites', COALESCE((
				SELECT jsonb_agg(jsonb_build_object(
					'id', s.id, 'code', s.site_code, 'name', s.display_name,
					'organisation_id', a.organisation_id, 'unit_id', a.unit_id
				) ORDER BY s.site_code)
				FROM platform.sites s
				LEFT JOIN siteatlas.estate_site_assignments a
				  ON a.tenant_id = s.tenant_id AND a.site_id = s.id
				WHERE s.tenant_id = $1
			), '[]'::jsonb)
		)`, tenant).Scan(&result)
	})
	return result, err
}

func (s *Store) CreateEstateEntry(ctx context.Context, principal identity.Principal, tenant, kind string, input EstateEntryInput) (EstateEntryResult, error) {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	if !landscapeCode.MatchString(input.Code) || !validName(input.Name) {
		return EstateEntryResult{}, ErrBadInput
	}

	var query string
	args := []any{tenant, input.Code, input.Name}
	switch kind {
	case "industries":
		query = `INSERT INTO siteatlas.estate_industries(tenant_id, code, name)
		         VALUES ($1, $2, $3) RETURNING id::text`
	case "organisations":
		if !recordID.MatchString(input.IndustryID) {
			return EstateEntryResult{}, ErrBadInput
		}
		query = `INSERT INTO siteatlas.estate_organisations(tenant_id, code, name, industry_id)
		         VALUES ($1, $2, $3, $4) RETURNING id::text`
		args = append(args, input.IndustryID)
	case "levels":
		if !recordID.MatchString(input.OrganisationID) {
			return EstateEntryResult{}, ErrBadInput
		}
		query = `INSERT INTO siteatlas.estate_levels(tenant_id, code, name, organisation_id)
		         VALUES ($1, $2, $3, $4) RETURNING id::text`
		args = append(args, input.OrganisationID)
	case "units":
		if !recordID.MatchString(input.OrganisationID) || !recordID.MatchString(input.LevelID) || !validRef(input.ParentID) {
			return EstateEntryResult{}, ErrBadInput
		}
		query = `INSERT INTO siteatlas.estate_units(tenant_id, code, name, organisation_id, level_id, parent_id)
		         VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`
		args = append(args, input.OrganisationID, input.LevelID, input.ParentID)
	default:
		return EstateEntryResult{}, ErrBadInput
	}

	var result EstateEntryResult
	err := s.withPrincipalWrite(ctx, principal, tenant, func(tx *sql.Tx, actor Actor) error {
		if !isAdmin(actor) {
			return ErrUnauthorised
		}
		return tx.QueryRowContext(ctx, query, args...).Scan(&result.ID)
	})
	return result, err
}

func (s *Store) AssignEstateSite(ctx context.Context, principal identity.Principal, tenant, site string, input EstateSiteInput) (EstateEntryResult, error) {
	if !recordID.MatchString(site) || !recordID.MatchString(input.OrganisationID) || !validRef(input.UnitID) {
		return EstateEntryResult{}, ErrBadInput
	}
	var result EstateEntryResult
	err := s.withPrincipalWrite(ctx, principal, tenant, func(tx *sql.Tx, actor Actor) error {
		if !isAdmin(actor) {
			return ErrUnauthorised
		}
		return tx.QueryRowContext(ctx, `
			INSERT INTO siteatlas.estate_site_assignments(tenant_id, site_id, organisation_id, unit_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id, site_id) DO UPDATE
			SET organisation_id = EXCLUDED.organisation_id, unit_id = EXCLUDED.unit_id
			RETURNING site_id::text`,
			tenant, site, input.OrganisationID, input.UnitID).Scan(&result.ID)
	})
	return result, err
}
