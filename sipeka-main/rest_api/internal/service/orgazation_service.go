package service

import (
	"errors"
	"sipeka/internal/model"
	"sipeka/internal/repository"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateOrganization(db *pgxpool.Pool, o model.Organization) error {
	if o.Name == "" { return errors.New("name required") }
	now := time.Now().UTC().Format(time.RFC3339)
	o.CreatedAt = now
	o.UpdatedAt = now
	return repository.InsertOrganization(db, o)
}

func GetUserOrganizations(db *pgxpool.Pool, userID int) ([]model.Organization, error) {
	return repository.GetOrgsByUser(db, userID)
}

func UpdateOrganization(db *pgxpool.Pool, o model.Organization) error {
	list, err := repository.GetOrgsByUser(db, o.UserID)
	if err != nil { return err }
	ok := false
	for _, v := range list { if v.ID == o.ID { ok = true; break } }
	if !ok { return errors.New("organization not found or not yours") }
	o.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return repository.UpdateOrganization(db, o)
}

func DeleteOrganization(db *pgxpool.Pool, id, userID int) error {
	all, err := repository.GetOrgsByUser(db, userID)
	if err != nil { return err }
	for _, v := range all {
		if v.ParentID != nil && *v.ParentID == id {
			return errors.New("cannot delete: has child organization")
		}
	}
	return repository.DeleteOrganization(db, id, userID)
}

func GetOrgTree(db *pgxpool.Pool, userID int) ([]model.Organization, error) {
	all, err := repository.GetOrgsByUser(db, userID)
	if err != nil { return nil, err }

	children := map[int][]model.Organization{}
	roots := []model.Organization{}
	for _, o := range all {
		if o.ParentID == nil {
			roots = append(roots, o)
		} else {
			children[*o.ParentID] = append(children[*o.ParentID], o)
		}
	}

	var traverse func(model.Organization) []model.Organization
	traverse = func(node model.Organization) []model.Organization {
		res := []model.Organization{node}
		for _, c := range children[node.ID] {
			res = append(res, traverse(c)...)
		}
		return res
	}

	out := []model.Organization{}
	for _, r := range roots {
		out = append(out, traverse(r)...)
	}
	return out, nil
}
