package province

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/yourorg/my-golang/internal/modules/audit"
	"github.com/yourorg/my-golang/internal/platform/database"
	"github.com/yourorg/my-golang/internal/platform/utils"
	apperrors "github.com/yourorg/my-golang/pkg/errors"
	"github.com/yourorg/my-golang/pkg/pagination"
)

const provinceCacheTTL = time.Hour

// Service defines the province use cases.
type Service interface {
	Create(ctx context.Context, req CreateProvinceRequest) (ProvinceResponse, error)
	Get(ctx context.Context, id string) (ProvinceResponse, error)
	Update(ctx context.Context, id string, req UpdateProvinceRequest) (ProvinceResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req ListProvincesRequest) (ProvinceListResponse, error)
}

// CacheStore is the Redis subset used for province by-ID caching.
// Postgres remains the source of truth; cache failures must never fail CRUD.
type CacheStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
}

type service struct {
	repo    Repository
	tx      database.TxManager
	auditor audit.Recorder
	cache   CacheStore
	log     *slog.Logger
	ttl     time.Duration
}

// NewService creates a new province Service. cache may be nil to disable caching.
func NewService(repo Repository, tx database.TxManager, auditor audit.Recorder, cache CacheStore, log *slog.Logger) Service {
	if log == nil {
		log = slog.Default()
	}
	return &service{repo: repo, tx: tx, auditor: auditor, cache: cache, log: log, ttl: provinceCacheTTL}
}

func (s *service) Create(ctx context.Context, req CreateProvinceRequest) (ProvinceResponse, error) {
	if err := s.ensureTitleAvailable(ctx, req.Title, nil); err != nil {
		return ProvinceResponse{}, err
	}
	if err := s.ensureCodeAvailable(ctx, req.Code, nil); err != nil {
		return ProvinceResponse{}, err
	}

	id, err := utils.NewUUIDv7()
	if err != nil {
		return ProvinceResponse{}, apperrors.NewInternalError(err)
	}

	var created Province
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.repo.Create(txCtx, Province{
			BaseModel: utils.BaseModel{ID: id},
			Title:     req.Title,
			Code:      req.Code,
		})
		if err != nil {
			switch {
			case errors.Is(err, ErrTitleExists):
				return apperrors.NewConflictError("a province with this title already exists")
			case errors.Is(err, ErrCodeExists):
				return apperrors.NewConflictError("a province with this code already exists")
			default:
				return apperrors.NewInternalError(err)
			}
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionProvincesCreate,
			Resource:   audit.ResourceProvince,
			ResourceID: &created.ID,
			Status:     audit.StatusSuccess,
			Metadata:   map[string]any{"title": created.Title, "code": created.Code},
		})
	})
	if err != nil {
		return ProvinceResponse{}, err
	}

	s.setCached(ctx, created)
	return ToProvinceResponse(created), nil
}

func (s *service) Get(ctx context.Context, id string) (ProvinceResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ProvinceResponse{}, apperrors.NewNotFoundError("province not found")
	}

	if p, ok := s.getCached(ctx, uid); ok {
		return ToProvinceResponse(p), nil
	}

	p, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ProvinceResponse{}, apperrors.NewNotFoundError("province not found")
		}
		return ProvinceResponse{}, apperrors.NewInternalError(err)
	}

	s.setCached(ctx, p)
	return ToProvinceResponse(p), nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateProvinceRequest) (ProvinceResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ProvinceResponse{}, apperrors.NewNotFoundError("province not found")
	}

	if req.Title != nil {
		if err := s.ensureTitleAvailable(ctx, *req.Title, &uid); err != nil {
			return ProvinceResponse{}, err
		}
	}
	if req.Code != nil {
		if err := s.ensureCodeAvailable(ctx, *req.Code, &uid); err != nil {
			return ProvinceResponse{}, err
		}
	}

	meta := map[string]any{}
	if req.Title != nil {
		meta["title"] = *req.Title
	}
	if req.Code != nil {
		meta["code"] = *req.Code
	}

	var updated Province
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.repo.Update(txCtx, uid, UpdateParams{
			Title: req.Title,
			Code:  req.Code,
		})
		if err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				return apperrors.NewNotFoundError("province not found")
			case errors.Is(err, ErrTitleExists):
				return apperrors.NewConflictError("a province with this title already exists")
			case errors.Is(err, ErrCodeExists):
				return apperrors.NewConflictError("a province with this code already exists")
			default:
				return apperrors.NewInternalError(err)
			}
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionProvincesUpdate,
			Resource:   audit.ResourceProvince,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
			Metadata:   meta,
		})
	})
	if err != nil {
		return ProvinceResponse{}, err
	}

	// After commit: drop any stale entry, then write-through the fresh row.
	// If SET fails after a successful DEL, the next GET misses and reloads Postgres.
	s.invalidate(ctx, updated.ID)
	s.setCached(ctx, updated)
	return ToProvinceResponse(updated), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return apperrors.NewNotFoundError("province not found")
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.SoftDelete(txCtx, uid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return apperrors.NewNotFoundError("province not found")
			}
			return apperrors.NewInternalError(err)
		}

		return s.auditor.Record(txCtx, audit.Entry{
			Action:     audit.ActionProvincesDelete,
			Resource:   audit.ResourceProvince,
			ResourceID: &uid,
			Status:     audit.StatusSuccess,
		})
	})
	if err != nil {
		return err
	}

	s.invalidate(ctx, uid)
	return nil
}

func (s *service) List(ctx context.Context, req ListProvincesRequest) (ProvinceListResponse, error) {
	// List stays uncached: page/search/sort produce a large key space and Postgres
	// remains the source of truth for collection reads.
	r := req.Request
	r.Normalize()
	r.SortBy = pagination.AllowedSortColumn(r.SortBy, AllowedSortColumns, DefaultSortColumn)

	provinces, total, err := s.repo.List(ctx, r)
	if err != nil {
		return ProvinceListResponse{}, apperrors.NewInternalError(err)
	}

	return pagination.NewResult(ToProvinceResponseList(provinces), r, total), nil
}

func (s *service) ensureTitleAvailable(ctx context.Context, title string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetByTitle(ctx, title)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a province with this title already exists")
		}
		return nil
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}

func (s *service) ensureCodeAvailable(ctx context.Context, code string, excludeID *uuid.UUID) error {
	existing, err := s.repo.GetByCode(ctx, code)
	switch {
	case err == nil:
		if excludeID == nil || existing.ID != *excludeID {
			return apperrors.NewConflictError("a province with this code already exists")
		}
		return nil
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return apperrors.NewInternalError(err)
	}
}

func provinceCacheKey(id uuid.UUID) string {
	return fmt.Sprintf("province:%s", id.String())
}

// getCached returns a cached province on hit. Misses and Redis/decode failures
// return ok=false so callers fall back to Postgres.
func (s *service) getCached(ctx context.Context, id uuid.UUID) (Province, bool) {
	if s.cache == nil {
		return Province{}, false
	}

	data, err := s.cache.Get(ctx, provinceCacheKey(id))
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			s.log.Warn("province: cache get failed, falling back to database",
				slog.String("id", id.String()),
				slog.String("error", err.Error()),
			)
		}
		return Province{}, false
	}

	var province Province
	if err := json.Unmarshal([]byte(data), &province); err != nil {
		s.log.Warn("province: cache unmarshal failed, falling back to database",
			slog.String("id", id.String()),
			slog.String("error", err.Error()),
		)
		s.invalidate(ctx, id)
		return Province{}, false
	}
	if province.ID == uuid.Nil {
		s.invalidate(ctx, id)
		return Province{}, false
	}
	return province, true
}

// setCached best-effort warms/updates the by-ID cache. Failures are logged only.
func (s *service) setCached(ctx context.Context, province Province) {
	if s.cache == nil {
		return
	}

	data, err := json.Marshal(province)
	if err != nil {
		s.log.Warn("province: cache marshal failed",
			slog.String("id", province.ID.String()),
			slog.String("error", err.Error()),
		)
		return
	}

	if err := s.cache.Set(ctx, provinceCacheKey(province.ID), string(data), s.ttl); err != nil {
		s.log.Warn("province: cache set failed",
			slog.String("id", province.ID.String()),
			slog.String("error", err.Error()),
		)
	}
}

// invalidate best-effort removes a by-ID cache entry after a successful write.
func (s *service) invalidate(ctx context.Context, id uuid.UUID) {
	if s.cache == nil {
		return
	}

	if err := s.cache.Del(ctx, provinceCacheKey(id)); err != nil {
		s.log.Warn("province: cache invalidate failed",
			slog.String("id", id.String()),
			slog.String("error", err.Error()),
		)
	}
}
