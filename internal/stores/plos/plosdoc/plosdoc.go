package plosdoc

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/loveyourstack/lys/lysmeta"
	"github.com/loveyourstack/lys/lyspg"
	"github.com/loveyourstack/lys/lystype"
)

const (
	name           string = "PLOS Document"
	schemaName     string = "plos"
	tableName      string = "document"
	viewName       string = "document"
	pkColName      string = "id"
	defaultOrderBy string = "id DESC"
)

type Input struct {
	Abstract string   `db:"abstract" json:"abstract,omitzero"`
	Body     string   `db:"body" json:"body,omitzero"`
	ExtId    string   `db:"ext_id" json:"ext_id,omitzero"`
	Subjects []string `db:"subjects" json:"subjects"`
	Title    string   `db:"title" json:"title,omitzero"`
}

type Model struct {
	Id        int64            `db:"id" json:"id,omitzero"`
	CreatedAt lystype.Datetime `db:"created_at" json:"created_at,omitzero"`
	//SearchVector pgtype.TSVector  `db:"search_vector" json:"search_vector,omitzero"` -- excluded from output: purely internal field for full-text search
	UpdatedAt lystype.Datetime `db:"updated_at" json:"updated_at,omitzero"` // assigned by trigger
	Input
}

var (
	plan, inputPlan lysmeta.Plan
)

func init() {
	var err error
	plan, err = lysmeta.Analyze(Model{})
	if err != nil {
		log.Fatalf("lysmeta.Analyze failed for %s.%s: %s", schemaName, tableName, err.Error())
	}
	inputPlan, _ = lysmeta.Analyze(Input{})
}

type Store struct {
	Db *pgxpool.Pool
}

func (s Store) Delete(ctx context.Context, id int64) error {
	return lyspg.DeleteUnique(ctx, s.Db, schemaName, tableName, pkColName, id)
}

func (s Store) GetName() string {
	return name
}
func (s Store) GetPlan() lysmeta.Plan {
	return plan
}

type FtsSearchResult struct {
	Id    int64   `db:"id" json:"id"`
	ExtId string  `db:"ext_id" json:"ext_id"`
	Title string  `db:"title" json:"title"`
	Rank  float64 `db:"rank" json:"rank"`
}

func (s Store) FtsSearch(ctx context.Context, qryText string, limit int) (results []FtsSearchResult, err error) {

	stmt := fmt.Sprintf(`SELECT d.id, d.ext_id, d.title, ts_rank(d.search_vector, q.query) AS rank
			FROM %s.%s AS d
			CROSS JOIN websearch_to_tsquery('english', $1) AS q(query)
			WHERE d.search_vector @@ q.query
			ORDER BY rank DESC, d.id
			LIMIT $2;`, schemaName, tableName)

	rows, _ := s.Db.Query(ctx, stmt, qryText, limit)
	results, err = pgx.CollectRows(rows, pgx.RowToStructByNameLax[FtsSearchResult])
	if err != nil {
		return nil, fmt.Errorf("pgx.CollectRows failed: %w", err)
	}

	return results, nil
}

func (s Store) Insert(ctx context.Context, input Input) (newId int64, err error) {
	return lyspg.Insert[Input, int64](ctx, s.Db, schemaName, tableName, pkColName, input)
}

func (s Store) Select(ctx context.Context, params lyspg.SelectParams) (items []Model, unpagedCount lyspg.TotalCount, err error) {
	return lyspg.Select[Model](ctx, s.Db, schemaName, tableName, viewName, defaultOrderBy, plan.DbNames(), params)
}

func (s Store) SelectById(ctx context.Context, id int64) (item Model, err error) {
	return lyspg.SelectUnique[Model](ctx, s.Db, schemaName, viewName, pkColName, id)
}

func (s Store) Update(ctx context.Context, input Input, id int64) (err error) {
	return lyspg.Update(ctx, s.Db, schemaName, tableName, pkColName, input, id)
}

func (s Store) UpdatePartial(ctx context.Context, assignmentsMap map[string]any, id int64) (err error) {
	return lyspg.UpdatePartial(ctx, s.Db, schemaName, tableName, pkColName, inputPlan.JsonKeyDbNameMap(), assignmentsMap, id)
}

func (s Store) Upsert(ctx context.Context, input Input) (err error) {

	stmt := fmt.Sprintf(`INSERT INTO %s.%s (%s) VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (ext_id) DO UPDATE SET abstract = EXCLUDED.abstract, body = EXCLUDED.body, subjects = EXCLUDED.subjects, title = EXCLUDED.title`,
		schemaName, tableName, strings.Join(inputPlan.DbNames(), ", "))

	_, err = s.Db.Exec(ctx, stmt, input.Abstract, input.Body, input.ExtId, input.Subjects, input.Title)
	if err != nil {
		return fmt.Errorf("s.Db.Exec failed: %w", err)
	}

	return nil
}

func (s Store) Validate(validate *validator.Validate, input Input) error {
	return lysmeta.Validate(validate, input)
}
