package tests

import (
	"context"
	"database/sql"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/joshey40/database_aethervault/internal/db"
	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
)

type DummyData struct {
	DB      *sql.DB
	Queries *dbqueries.Queries
}

func (d *DummyData) CreateData() {
	ctx := context.Background()
	userUUID, _ := uuid.NewV7()
	hash, _ := argon2id.CreateHash("CoolPasswd", argon2id.DefaultParams)
	userParams := dbqueries.CreateUserParams{
		UserID:            userUUID,
		Username:          "CoolGuy",
		Pwhash:            hash,
		Role:              0,
		CollectionVersion: 3,
	}
	deviceUUID, _ := uuid.NewV7()
	deviceParams := dbqueries.CreateDeviceParams{
		DeviceID:   deviceUUID,
		UserID:     userUUID,
		LastSeen:   1234,
		DeviceName: "CoolDevice",
	}
	folderUUID1, _ := uuid.NewV7()
	folderParams1 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID1,
		FolderName:   "CoolFolder1",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: false},
		IsPrivate:    0,
		Color:        "aabbcc",
		IsDeck:       0,
		Format:       db.NullString{String: "", Valid: false},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{Int64: 0, Valid: false},
		UserID:       userUUID,
		VersionAt:    1,
	}

	folderUUID2, _ := uuid.NewV7()
	folderParams2 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID2,
		FolderName:   "CoolFolder2",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		IsDeck:       0,
		Format:       db.NullString{},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{},
		UserID:       userUUID,
		VersionAt:    3,
	}

	folderUUID3, _ := uuid.NewV7()
	folderParams3 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID3,
		FolderName:   "Cool Deck",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		IsDeck:       1,
		Format:       db.NullString{String: "Commander", Valid: true},
		Description:  "A very cool Deck",
		Bracket:      db.NullInt64{Int64: 3, Valid: true},
		UserID:       userUUID,
		VersionAt:    2,
	}

	ceUUID, _ := uuid.NewV7()
	ceParams := dbqueries.CreateCollectionEntryParams{
		CollectionEntryID: ceUUID,
		ScryfallID:        "scryfallID",
		IsProxy:           0,
		IsAltered:         0,
		IsSigned:          0,
		Quality:           3,
		UserID:            userUUID,
		Finish:            1,
		FolderID:          folderUUID1,
		VersionAt:         1,
		IsOwned:           1,
	}

	_, err := d.Queries.CreateUser(ctx, userParams)
	if err != nil {
		zap.L().Error("Could not create user", zap.Error(err))
	}

	_, err = d.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("Could not create Device", zap.Error(err))
	}

	_, err = d.Queries.CreateFolder(ctx, folderParams1)
	if err != nil {
		zap.L().Error("Could not create folder 1", zap.Error(err))
	}
	_, err = d.Queries.CreateFolder(ctx, folderParams2)
	if err != nil {
		zap.L().Error("Could not create folder 2", zap.Error(err))
	}
	_, err = d.Queries.CreateFolder(ctx, folderParams3)
	if err != nil {
		zap.L().Error("Could not create folder 3", zap.Error(err))
	}
	_, err = d.Queries.CreateCollectionEntry(ctx, ceParams)
	if err != nil {
		zap.L().Error("Could not create collection entry", zap.Error(err))
	}
}
