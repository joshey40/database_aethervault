package services

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
	"go.uber.org/zap"
)

type SyncService struct {
	DB      *sql.DB
	Queries *dbqueries.Queries
}

type SyncObject struct {
	CurrVersion       int
	Folders           []dbqueries.Folder
	CollectionEntries []dbqueries.Collectionentry
}

func NewSyncService(db *sql.DB, queries *dbqueries.Queries) *SyncService {
	return &SyncService{
		DB:      db,
		Queries: queries,
	}
}

func (s *SyncService) UserPush(ctx context.Context, data SyncObject, userVersion int, userID string) error {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return ErrNegVersion
	}

	// var folders SyncObject

	// err := json.Unmarshal([]byte(data), &folders)
	// if err != nil {
	// 	zap.L().Warn("The user push content unmarshalling failed", zap.Error(err))
	// 	return ErrInvalidPushData
	// }

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	if err != nil {
		zap.L().Error("Could not begin transaction", zap.Error(err))
		return ErrInternal
	}
	defer tx.Rollback()
	qtx := s.Queries.WithTx(tx)
	for _, folder := range data.Folders {
		params := dbqueries.CreateFolderParams(folder)
		_, err = qtx.CreateFolder(ctx, params)
		if err != nil {
			zap.L().Warn("Folder could not be created", zap.Error(err))
			return ErrInvalidPushData
		}
	}
	tx.Commit()

	return nil
}

func (s *SyncService) UserPull(ctx context.Context, userVersion int, userID string) (*SyncObject, error) {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return &SyncObject{}, ErrNegVersion
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		zap.L().Warn("Converting userID to uuid was not successful", zap.String("userID", userID), zap.Error(err))
		return &SyncObject{}, ErrInternal
	}
	folderQueryParams := dbqueries.GetAllFoldersFromUserWithVerParams{
		UserID:      userUUID,
		UserVersion: int64(userVersion),
	}
	folders, err := s.Queries.GetAllFoldersFromUserWithVer(ctx, folderQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user folders was not successful", zap.Error(err))
		return &SyncObject{}, ErrInternal
	}

	user, err := s.Queries.GetUserByID(ctx, userUUID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return &SyncObject{}, ErrInternal
	}

	collectionEntryQueryParams := dbqueries.GetAllCollectionEntriesFromUserWithVerParams{
		UserID:      userUUID,
		UserVersion: int64(userVersion),
	}

	collectionEntries, err := s.Queries.GetAllCollectionEntriesFromUserWithVer(ctx, collectionEntryQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user collection entries was not successful", zap.Error(err))
		return &SyncObject{}, ErrInternal
	}

	syncObject := SyncObject{
		CurrVersion:       int(user.CollectionVersion),
		Folders:           folders,
		CollectionEntries: collectionEntries,
	}

	return &syncObject, nil
}

func (s *SyncService) CurrVersion(ctx context.Context, userID string) (int, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		zap.L().Warn("Converting userID to uuid was not successful", zap.String("userID", userID), zap.Error(err))
		return -1, ErrInternal
	}

	user, err := s.Queries.GetUserByID(ctx, userUUID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return -1, ErrInternal
	}
	return int(user.CollectionVersion), nil
}
