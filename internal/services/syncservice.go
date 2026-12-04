package services

import (
	"context"
	"database/sql"
	"encoding/json"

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

func (s *SyncService) UserPush(ctx context.Context, data string, userVersion int, userID string) error {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return ErrNegVersion
	}

	var folders SyncObject

	err := json.Unmarshal([]byte(data), &folders)
	if err != nil {
		zap.L().Warn("The user push content unmarshalling failed", zap.Error(err))
		return ErrInvalidPushData
	}

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	if err != nil {
		zap.L().Error("Could not begin transaction", zap.Error(err))
		return ErrInternal
	}
	defer tx.Rollback()
	qtx := s.Queries.WithTx(tx)
	for _, folder := range folders.Folders {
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

func (s *SyncService) UserPull(ctx context.Context, userVersion int, userID string) (string, error) {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return "", ErrNegVersion
	}
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		zap.L().Warn("Converting userID to uuid was not successful", zap.String("userID", userID), zap.Error(err))
	}
	folderQueryParams := dbqueries.GetAllFoldersFromUserWithVerParams{
		UserID:      userUUID,
		UserVersion: int64(userVersion),
	}
	folders, err := s.Queries.GetAllFoldersFromUserWithVer(ctx, folderQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user folders was not successful", zap.Error(err))
		return "", ErrInternal
	}
	syncFolder := SyncObject{
		Folders: folders,
	}
	jsonFolder, err := json.Marshal(syncFolder)
	if err != nil {
		zap.L().Error("Marshalling the Folders did not work", zap.Error(err))
	}
	return string(jsonFolder), nil
}
