package repository

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"CommentTree/internal/domain"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
)

//go:embed queries/comments/create.sql
var sqlCreate string

//go:embed queries/comments/get_subtree.sql
var sqlGetSubtree string

//go:embed queries/comments/get_roots.sql
var sqlGetRoots string

//go:embed queries/comments/count_roots.sql
var sqlCountRoots string

//go:embed queries/comments/delete_subtree.sql
var sqlDeleteSubtree string

//go:embed queries/comments/exists.sql
var sqlExists string

//go:embed queries/comments/search.sql
var sqlSearch string

type CommentRepositoryImpl struct {
	db *pgxdriver.Postgres
}

func NewCommentRepository(db *pgxdriver.Postgres) domain.CommentRepository {
	return &CommentRepositoryImpl{db: db}
}

// Create — вставляет новый комментарий.
// Если parentID == nil, path = '<newid>', иначе path = parent.path || '<newid>'.
// Возвращает заполненный Comment с ID, Path, CreatedAt.
// SQL: nextval для id, затем INSERT с path через ltree-конкатенацию, RETURNING.
func (r *CommentRepositoryImpl) Create(ctx context.Context, parentID *int64, author, content string) (*domain.Comment, error) {
	var c domain.Comment
	_ = r.db.QueryRow(ctx, sqlCreate, parentID, author, content)
	return &c, errors.New("not implemented")
}

// GetSubtree — возвращает узел rootID и всех его потомков.
// WHERE path <@ (SELECT path FROM comments WHERE id = $1)
// ORDER BY path — даёт DFS-порядок, предки всегда перед потомками.
// nlevel(path) - 1 → Depth.
// Если строк 0 — возвращает domain.ErrNotFound.
func (r *CommentRepositoryImpl) GetSubtree(ctx context.Context, rootID int64) ([]domain.Comment, error) {
	rows, err := r.db.Query(ctx, sqlGetSubtree, rootID)
	if err != nil {
		return nil, fmt.Errorf("get subtree: %w", err)
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err = rows.Scan(&c.ID, &c.Path, &c.Author, &c.Content, &c.CreatedAt, &c.Depth); err != nil {
			return nil, fmt.Errorf("get subtree: scan: %w", err)
		}
		comments = append(comments, c)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get subtree: rows: %w", err)
	}
	if len(comments) == 0 {
		return nil, domain.ErrNotFound
	}
	return comments, nil
}

// GetRoots — страница корневых комментариев (nlevel(path) = 1).
// Сортировка: params.Sort = "created_at_desc" | "created_at_asc".
// Нужно два запроса: sqlGetRoots (LIMIT/OFFSET) + sqlCountRoots (total).
// Обрати внимание: сортировка передаётся как литерал в SQL, не как параметр —
// squirrel.Expr или два отдельных файла get_roots_desc.sql / get_roots_asc.sql.
func (r *CommentRepositoryImpl) GetRoots(ctx context.Context, params domain.GetRootsParams) ([]domain.Comment, int, error) {
	return nil, 0, errors.New("not implemented")
}

// Delete — удаляет комментарий id и всё поддерево (hard delete).
// WHERE path <@ (SELECT path FROM comments WHERE id = $1)
// Если затронуто 0 строк — domain.ErrNotFound.
func (r *CommentRepositoryImpl) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, sqlDeleteSubtree, id)
	if err != nil {
		return fmt.Errorf("delete subtree: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Exists — проверяет существование комментария по id.
// SELECT EXISTS(SELECT 1 FROM comments WHERE id = $1)
func (r *CommentRepositoryImpl) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, sqlExists, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists: %w", err)
	}
	return exists, nil
}

// Search — полнотекстовый поиск по search_tsv.
// WHERE search_tsv @@ plainto_tsquery('russian', $1)
// ORDER BY ts_rank(search_tsv, plainto_tsquery('russian', $1)) DESC
// LIMIT $2
// nlevel(path) - 1 → Depth.
func (r *CommentRepositoryImpl) Search(ctx context.Context, query string, limit int) ([]domain.Comment, error) {
	rows, err := r.db.Query(ctx, sqlSearch, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err = rows.Scan(&c.ID, &c.Path, &c.Author, &c.Content, &c.CreatedAt, &c.Depth); err != nil {
			return nil, fmt.Errorf("search: scan: %w", err)
		}
		comments = append(comments, c)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("search: rows: %w", err)
	}
	return comments, nil
}
