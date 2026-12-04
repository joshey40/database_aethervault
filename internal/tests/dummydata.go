package tests

import (
	"context"
	"database/sql"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"go.uber.org/zap"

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
		CollectionVersion: 0,
	}
	deviceUUID, _ := uuid.NewV7()
	deviceParams := dbqueries.CreateDeviceParams{
		DeviceID:   deviceUUID,
		UserID:     userUUID,
		LastSeen:   1234,
		DeviceName: "CoolDevice",
	}
	folderUUID, _ := uuid.NewV7()
	folderParams := dbqueries.CreateFolderParams{
		FolderID:     folderUUID,
		FolderName:   "CoolFolder",
		ParentFolder: sql.NullString{},
		IsPrivate:    0,
		Color:        "aabbcc",
		IsDeck:       0,
		Format:       sql.NullString{},
		Description:  "A very cool Folder",
		Bracket:      sql.NullInt64{},
		UserID:       userUUID,
		VersionAt:    1,
	}
	_, err := d.Queries.CreateUser(ctx, userParams)
	if err != nil {
		zap.L().Error("Could not create user", zap.Error(err))
	}

	_, err = d.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("Could not create Device", zap.Error(err))
	}

	_, err = d.Queries.CreateFolder(ctx, folderParams)
	if err != nil {
		zap.L().Error("Could not create folder", zap.Error(err))
	}
}
