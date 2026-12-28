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

type PullObject struct {
	CurrVersion       int
	Folders           []dbqueries.GetAllFoldersFromUserWithVerRow
	CollectionEntries []dbqueries.GetAllCEsFromUserWithVerRow
}

type PushObject struct {
	Folders           []dbqueries.GetAllFoldersFromUserWithVerRow
	CollectionEntries []dbqueries.GetAllCEsFromUserWithVerRow
}

func NewSyncService(db *sql.DB, queries *dbqueries.Queries) *SyncService {
	return &SyncService{
		DB:      db,
		Queries: queries,
	}
}

func (s *SyncService) UserPush(ctx context.Context, data *PushObject, userVersion int, userID int64) error {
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

	newVersion := collVersion + 1

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	if err != nil {
		zap.L().Error("Could not begin transaction", zap.Error(err))
		return ErrInternal
	}
	defer tx.Rollback()
	qtx := s.Queries.WithTx(tx)
	for _, folder := range data.Folders {
		folder.VersionAt = newVersion
		params := dbqueries.CreateFolderParams(folder)
		_, err = qtx.CreateFolder(ctx, params)
		if err != nil {
			zap.L().Warn("Folder could not be created", zap.Error(err))
			return ErrInvalidPushData
		}
	}
	for _, ce := range data.CollectionEntries {
		ce.VersionAt = newVersion
		params := dbqueries.UpsertCEParams(ce)
		_, err = qtx.UpsertCE(ctx, params)
		if err != nil {
			zap.L().Warn("Collection entry could not be created or updated", zap.Error(err))
			return ErrInvalidPushData
		}
	}
	params := dbqueries.UpdateUserCollVerParams{
		CollectionVersion: newVersion,
		UserID:            userID,
	}
	err = qtx.UpdateUserCollVer(ctx, params)
	if err != nil {
		zap.L().Error("Could not update user collection version (however we landed here)", zap.Error(err))
		return ErrInternal
	}
	tx.Commit()

	return nil
}

func (s *SyncService) UserPull(ctx context.Context, userVersion int, userID int64) (*PullObject, error) {
	if userVersion < 0 {
		zap.L().Warn("User version cannot be negative", zap.Int("user version", userVersion))
		return &PullObject{}, ErrNegVersion
	}

	folderQueryParams := dbqueries.GetAllFoldersFromUserWithVerParams{
		UserID:      userID,
		UserVersion: int64(userVersion),
	}
	folders, err := s.Queries.GetAllFoldersFromUserWithVer(ctx, folderQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user folders was not successful", zap.Error(err))
		return &PullObject{}, ErrInternal
	}

	user, err := s.Queries.GetUserByID(ctx, userID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return &PullObject{}, ErrInternal
	}

	collectionEntryQueryParams := dbqueries.GetAllCEsFromUserWithVerParams{
		UserID:      userID,
		UserVersion: int64(userVersion),
	}

	collectionEntries, err := s.Queries.GetAllCEsFromUserWithVer(ctx, collectionEntryQueryParams)
	if err != nil {
		zap.L().Error("Retreiving user collection entries was not successful", zap.Error(err))
		return &PullObject{}, ErrInternal
	}

	PullObject := PullObject{
		CurrVersion:       int(user.CollectionVersion),
		Folders:           folders,
		CollectionEntries: collectionEntries,
	}

	return &PullObject, nil
}

func (s *SyncService) CurrVersion(ctx context.Context, userID int64) (int, error) {

	user, err := s.Queries.GetUserByID(ctx, userID)
	if err != nil {
		zap.L().Error("Retreiving user was not successful", zap.Error(err))
		return -1, ErrInternal
	}
	return int(user.CollectionVersion), nil
}
