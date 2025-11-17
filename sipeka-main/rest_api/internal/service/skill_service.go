package service

import (
	"context"
	"errors"
	"sipeka/internal/model"
	"sipeka/internal/repository"
	"sipeka/pkg/response"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Result[T any] struct {
	Value T
	Err   error
}

func Ok[T any](v T) Result[T]   { return Result[T]{Value: v, Err: nil} }
func Fail[T any](e error) Result[T] { var zero T; return Result[T]{Value: zero, Err: e} }

func (r Result[T]) Map[R any](f func(T) R) Result[R] {
	if r.Err != nil { return Fail[R](r.Err) }
	return Ok(f(r.Value))
}

func (r Result[T]) Bind[R any](f func(T) Result[R]) Result[R] {
	if r.Err != nil { return Fail[R](r.Err) }
	return f(r.Value)
}

func MapSlice[T any, R any](in []T, fn func(T) R) []R {
	out := make([]R, 0, len(in))
	for _, v := range in { out = append(out, fn(v)) }
	return out
}

func FilterSlice[T any](in []T, pred func(T) bool) []T {
	out := []T{}
	for _, v := range in { if pred(v) { out = append(out, v) } }
	return out
}

func ReduceSlice[T any, R any](in []T, init R, red func(R, T) R) R {
	acc := init
	for _, v := range in { acc = red(acc, v) }
	return acc
}

func copySkills(in []model.Skill) []model.Skill {
	out := make([]model.Skill, len(in))
	copy(out, in)
	return out
}

func validateSkillPure(s model.Skill) error {
	if s.Name == "" { return errors.New("name required") }
	if s.Level == "" { return errors.New("level required") }
	return nil
}

func CreateSkill(db *pgxpool.Pool, s model.Skill) error {
	if err := validateSkillPure(s); err != nil { return err }
	now := time.Now().UTC().Format(time.RFC3339)
	attachTS := func(in model.Skill) model.Skill {
		out := in
		out.CreatedAt = now
		out.UpdatedAt = now
		return out
	}

	payload := attachTS(s)
	if err := repository.InsertSkill(db, payload); err != nil { return err }
	return nil
}

func GetUserSkills(db *pgxpool.Pool, userID int) Result[[]model.Skill] {
	raw, err := repository.GetSkillsByUserID(db, userID)
	if err != nil { return Fail[[]model.Skill](err) }
	normalize := func(s model.Skill) model.Skill { s2 := s; return s2 } 
	mapped := MapSlice(raw, normalize)
	filtered := FilterSlice(mapped, func(s model.Skill) bool { return s.Level != "" })
	return Ok(copySkills(filtered))
}

func UpdateSkill(db *pgxpool.Pool, s model.Skill) error {
	updater := func(name, level string) func(model.Skill) model.Skill {
		return func(cur model.Skill) model.Skill {
			updated := cur
			if name != "" { updated.Name = name }
			if level != "" { updated.Level = level }
			updated.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			return updated
		}
	}

	curList, err := repository.GetSkillsByUserID(db, s.UserID)
	if err != nil { return err }
	var found *model.Skill
	for _, v := range curList {
		if v.ID == s.ID { vv := v; found = &vv; break }
	}
	if found == nil { return errors.New("skill not found or not yours") }
	transform := updater(s.Name, s.Level)
	newStruct := transform(*found)

	if err := repository.UpdateSkill(db, newStruct); err != nil { return err }
	return nil
}

func DeleteSkill(db *pgxpool.Pool, id, userID int) error {
	list, err := repository.GetSkillsByUserID(db, userID)
	if err != nil { return err }
	ok := false
	for _, v := range list { if v.ID == id { ok = true; break } }
	if !ok { return errors.New("not found or unauthorized") }
	return repository.DeleteSkill(db, id, userID)
}

func BatchNormalizeSkillNames(db *pgxpool.Pool, userID int) Result[[]model.Skill] {
	raw, err := repository.GetSkillsByUserID(db, userID)
	if err != nil { return Fail[[]model.Skill](err) }

	in := make(chan model.Skill)
	out := make(chan model.Skill)
	workers := 3

	worker := func(ctx context.Context, in <-chan model.Skill, out chan<- model.Skill) {
		for s := range in {
			s2 := s
			s2.Name = s2.Name
			out <- s2
		}
	}

	for i := 0; i < workers; i++ {
		go worker(context.Background(), in, out)
	}

	go func() {
		for _, s := range raw { in <- s }
		close(in)
	}()

	collected := make([]model.Skill, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		collected = append(collected, <-out)
	}
	return Ok(copySkills(collected))
}
