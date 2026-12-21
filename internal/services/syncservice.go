package services

import (
	"context"
	"database/sql"

	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
	"go.uber.org/zap"
)

type SyncService struct {
	DB      *sql.DB
	Queries *dbqueries.Queries
}

type SyncObject struct {
	CurrVersion       int
	Folders           []dbqueries.GetAllFoldersFromUserWithVerRow
	CollectionEntries []dbqueries.GetAllCollectionEntriesFromUserWithVerRow
}

func NewSyncService(db *sql.DB, queries *dbqueries.Queries) *SyncService {
	return &SyncService{
		DB:      db,
		Queries: queries,
	}
}

func (s *SyncService) UserPush(ctx context.Context, data *SyncObject, userVersion int, userID int64) error {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return ErrNegVersion
	}

	collVersion, err := s.Queries.GetUserCollVer(ctx, userID)
	if collVersion != int64(userVersion) {
		zap.L().Warn("User collection has different version than server collection", zap.Int("Server version", int(collVersion)), zap.Int("User version", userVersion))
		return ErrOutOfSync
	}

	//check if all data contains the correct user
	for _, folder := range data.Folders {
		if folder.UserID != userID {
			zap.L().Warn("Push data has object with wrong user ID", zap.Int64("userID", userID), zap.Int64("folder.UserID", folder.UserID))
			return ErrWrongUser
		}
	}
	for _, ce := range data.CollectionEntries {
		if ce.UserID != userID {
			zap.L().Warn("Push data has object with wrong user ID", zap.Int64("userID", userID), zap.Int64("ce.UserID", ce.UserID))
			return ErrWrongUser
		}
	}

	// newVersion := collVersion + 1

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
	for _, ce := range data.CollectionEntries {
		params := dbqueries.CreateCollectionEntryParams(ce)
		_, err = qtx.CreateCollectionEntry(ctx, params)
		if err != nil {
			zap.L().Warn("Collection entry could not be created", zap.Error(err))
			return ErrInvalidPushData
		}
	}
	tx.Commit()

	return nil
}

func (s *SyncService) UserPull(ctx context.Context, userVersion int, userID int64) (*SyncObject, error) {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return &SyncObject{}, ErrNegVersion
	}

	folderQueryParams := dbqueries.GetAllFoldersFromUserWithVerParams{
		UserID:      userID,
		UserVersion: int64(userVersion),
	}
	folders, err := s.Queries.GetAllFoldersFromUserWithVer(ctx, folderQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user folders was not successful", zap.Error(err))
		return &SyncObject{}, ErrInternal
	}

	user, err := s.Queries.GetUserByID(ctx, userID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return &SyncObject{}, ErrInternal
	}

	collectionEntryQueryParams := dbqueries.GetAllCollectionEntriesFromUserWithVerParams{
		UserID:      userID,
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

func (s *SyncService) CurrVersion(ctx context.Context, userID int64) (int, error) {

	user, err := s.Queries.GetUserByID(ctx, userID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return -1, ErrInternal
	}
	return int(user.CollectionVersion), nil
}
