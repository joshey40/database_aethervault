package tests

import (
	"context"
	"database/sql"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/joshey40/database_aethervault/internal/config"
	"github.com/joshey40/database_aethervault/internal/db"
	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
)

type DummyData struct {
	DB      *sql.DB
	Queries *dbqueries.Queries
	Config  *config.Config
}

type dummyUser struct {
	UserID            uuid.UUID `fake:"-"`
	Username          string    `fake:"-"`
	Pwhash            string    `fake:"-"`
	Role              int64     `fake:"{number:0,1}"`
	CollectionVersion int64     `fake:"{number:0,999}"`
}

type dummyDevice struct {
	DeviceID   uuid.UUID `fake:"-"`
	UserID     uuid.UUID `fake:"-"`
	LastSeen   int64     `fake:"{number:1790000000, 1799999999}"`
	DeviceName string    `fake:"{productname}"`
}

type dummyFolder struct {
	FolderID     uuid.UUID     `fake:"-"`
	FolderName   string        `fake:"{name}"`
	ParentFolder uuid.NullUUID `fake:"-"`
	IsPrivate    int64         `fake:"{number:0,1}"`
	Color        string        `fake:"{regex:[abcdef0123456789]{6}}"`
	Format       db.NullString `fake:"-"`
	Description  string        `fake:"{productdescription}"`
	Bracket      db.NullInt64  `fake:"-"`
	UserID       uuid.UUID     `fake:"-"`
	VersionAt    int64         `fake:"-"`
	FolderType   db.NullString `fake:"-"`
	AddedAt      int64         `fake:"{number:1790000000, 1799999999}"`
}

type dummyCollectionEntry struct {
	CollectionEntryID uuid.UUID     `fake:"-"`
	ScryfallID        string        `fake:"id"`
	IsProxy           int64         `fake:"{number:0,1}"`
	IsAltered         int64         `fake:"{number:0,1}"`
	IsSigned          int64         `fake:"{number:0,1}"`
	Quality           int64         `fake:"{number:0,5}"`
	UserID            uuid.UUID     `fake:"-"`
	Finish            int64         `fake:"{number:0,2}"`
	FolderID          uuid.NullUUID `fake:"-"`
	VersionAt         int64         `fake:"-"`
	IsOwned           int64         `fake:"{number:0,1}"`
	AddedAt           int64         `fake:"{number:1790000000, 1799999999}"`
}

func (d *DummyData) CreateData() {
	zap.L().Debug("Start creating dummy data. Please hold the lion...")
	err := gofakeit.Seed(420)
	if err != nil {
		zap.L().Error("Could not generate gofakeit seed", zap.Error(err))
		return
	}
	ctx := context.Background()
	userUUID, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	hash, err := argon2id.CreateHash("CoolPasswd", argon2id.DefaultParams)
	if err != nil {
		zap.L().Error("Could not generate passwd hash", zap.Error(err))
		return
	}
	userParams := dbqueries.CreateUserParams{
		UserID:            userUUID,
		Username:          "CoolGuy",
		Pwhash:            hash,
		Role:              0,
		CollectionVersion: 3,
	}
	deviceUUID, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	deviceParams := dbqueries.CreateDeviceParams{
		DeviceID:   deviceUUID,
		UserID:     userUUID,
		LastSeen:   1234,
		DeviceName: "CoolDevice",
	}
	folderUUID1, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	folderParams1 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID1,
		FolderName:   "CoolFolder1",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: false},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{String: "", Valid: false},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{Int64: 0, Valid: false},
		UserID:       userUUID,
		VersionAt:    1,
		FolderType:   db.NullString{Valid: false},
		AddedAt:      4321,
	}

	folderUUID2, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	folderParams2 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID2,
		FolderName:   "CoolFolder2",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{},
		UserID:       userUUID,
		VersionAt:    3,
		FolderType:   db.NullString{Valid: false},
		AddedAt:      4321,
	}

	folderUUID3, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	folderParams3 := dbqueries.CreateFolderParams{
		FolderID:     folderUUID3,
		FolderName:   "Cool Deck",
		ParentFolder: uuid.NullUUID{UUID: folderUUID1, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{String: "Commander", Valid: true},
		Description:  "A very cool Deck",
		Bracket:      db.NullInt64{Int64: 3, Valid: true},
		UserID:       userUUID,
		VersionAt:    2,
		FolderType:   db.NullString{Valid: false},
		AddedAt:      4321,
	}

	ceUUID, err := uuid.NewV7()
	if err != nil {
		zap.L().Error("Could not generate uuid", zap.Error(err))
		return
	}
	ceParams := dbqueries.CreateCollectionEntryParams{
		CollectionEntryID: ceUUID,
		ScryfallID:        "scryfallID",
		IsProxy:           0,
		IsAltered:         0,
		IsSigned:          0,
		Quality:           3,
		UserID:            userUUID,
		Finish:            1,
		FolderID:          uuid.NullUUID{UUID: folderUUID1, Valid: true},
		VersionAt:         1,
		IsOwned:           1,
		AddedAt:           12345,
	}
	_, err = d.Queries.CreateUser(ctx, userParams)
	if err != nil {
		zap.L().Error("Could not create user", zap.Error(err))
		return
	}

	_, err = d.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("Could not create Device", zap.Error(err))
		return
	}

	_, err = d.Queries.CreateFolder(ctx, folderParams1)
	if err != nil {
		zap.L().Error("Could not create folder 1", zap.Error(err))
		return
	}
	_, err = d.Queries.CreateFolder(ctx, folderParams2)
	if err != nil {
		zap.L().Error("Could not create folder 2", zap.Error(err))
		return
	}
	_, err = d.Queries.CreateFolder(ctx, folderParams3)
	if err != nil {
		zap.L().Error("Could not create folder 3", zap.Error(err))
		return
	}
	_, err = d.Queries.CreateCollectionEntry(ctx, ceParams)
	if err != nil {
		zap.L().Error("Could not create collection entry", zap.Error(err))
		return
	}
	dummyUserParams, err := createDummyUserParams(d.Config.DevOptions.NumUsers, d.Config.DevOptions.DefaultPasswd)
	if err != nil {
		zap.L().Error("Could not create collection user params", zap.Error(err))
		return
	}
	dummyDeviceParams, err := createDummyDeviceParams(d.Config.DevOptions.NumDevices, *dummyUserParams)
	if err != nil {
		zap.L().Error("Could not create collection device params", zap.Error(err))
		return
	}
	dummyFolderParams, err := createDummyFolderParams(d.Config.DevOptions.NumFolders, *dummyUserParams)
	if err != nil {
		zap.L().Error("Could not create collection folder params", zap.Error(err))
		return
	}
	dummyCEParams, err := createDummyCEParams(d.Config.DevOptions.NumCEs, *dummyUserParams, *dummyFolderParams)
	if err != nil {
		zap.L().Error("Could not create collection entry params", zap.Error(err))
		return
	}
	tx, err := d.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	defer tx.Rollback()
	qtx := d.Queries.WithTx(tx)
	if err != nil {
		zap.L().Error("Could not start transaction", zap.Error(err))
		return
	}
	for _, param := range *dummyUserParams {
		_, err = qtx.CreateUser(ctx, param)
		if err != nil {
			zap.L().Error("Could not create user", zap.Error(err))
			return
		}
	}
	for _, param := range *dummyDeviceParams {
		_, err = qtx.CreateDevice(ctx, param)
		if err != nil {
			zap.L().Error("Could not create device", zap.Error(err))
			return
		}
	}
	for _, param := range *dummyFolderParams {
		_, err = qtx.CreateFolder(ctx, param)
		if err != nil {
			zap.L().Error("Could not create folder", zap.Error(err))
			return
		}
	}
	for _, param := range *dummyCEParams {
		_, err = qtx.CreateCollectionEntry(ctx, param)
		if err != nil {
			zap.L().Error("Could not create collection entry", zap.Error(err))
			return
		}
	}
	zap.L().Sugar().Debugf("Number of users: %d", len(*dummyUserParams))
	for i, param := range *dummyUserParams {
		zap.L().Sugar().Debugf("User: %d  Username: %s", i, param.Username)
	}
	tx.Commit()
	zap.L().Debug("Finished creating dummy data. Thank you for holding the lion.")
}

func createDummyUserParams(amount int, defaultPasswd string) (*[]dbqueries.CreateUserParams, error) {
	var userParams []dbqueries.CreateUserParams
	for range amount {
		user := dummyUser{}
		err := gofakeit.Struct(&user)
		if err != nil {
			return &userParams, err
		}
		uuid, err := uuid.NewV7()
		if err != nil {
			return &userParams, err
		}
		user.UserID = uuid
		alreadyExists := true
		for alreadyExists {
			username := gofakeit.Username()

			alreadyExists = false
			for _, otherUsers := range userParams {
				if otherUsers.Username == username {
					alreadyExists = true
				}
			}
			user.Username = username
		}

		var hash string
		if defaultPasswd == "" {
			hash, err = argon2id.CreateHash(gofakeit.Password(true, true, true, true, false, gofakeit.IntRange(6, 26)), argon2id.DefaultParams)
		} else {
			hash, err = argon2id.CreateHash(defaultPasswd, argon2id.DefaultParams)
		}
		if err != nil {
			return &userParams, err
		}
		user.Pwhash = hash
		userParams = append(userParams, (dbqueries.CreateUserParams(user)))
	}
	return &userParams, nil
}

func createDummyDeviceParams(amount int, users []dbqueries.CreateUserParams) (*[]dbqueries.CreateDeviceParams, error) {
	var deviceParams []dbqueries.CreateDeviceParams
	for range amount {
		device := dummyDevice{}
		err := gofakeit.Struct(&device)
		if err != nil {
			return &deviceParams, err
		}
		deviceUUID, err := uuid.NewV7()
		if err != nil {
			return &deviceParams, err
		}
		device.DeviceID = deviceUUID
		userNumber := gofakeit.Number(0, len(users)-1)
		device.UserID = users[userNumber].UserID
		deviceParams = append(deviceParams, dbqueries.CreateDeviceParams(device))
	}
	return &deviceParams, nil
}

func createDummyFolderParams(amount int, users []dbqueries.CreateUserParams) (*[]dbqueries.CreateFolderParams, error) {
	var folderParams []dbqueries.CreateFolderParams
	for range amount {
		folder := dummyFolder{}
		err := gofakeit.Struct(&folder)
		if err != nil {
			return &folderParams, err
		}
		folderUUID, err := uuid.NewV7()
		if err != nil {
			return &folderParams, err
		}
		folder.FolderID = folderUUID
		userNumber := gofakeit.Number(0, len(users)-1)
		folder.UserID = users[userNumber].UserID
		hasParent := gofakeit.Bool()
		if hasParent && len(folderParams) > 0 {
			folderNumber := gofakeit.Number(0, len(folderParams)-1)
			folder.ParentFolder = uuid.NullUUID{UUID: folderParams[folderNumber].FolderID, Valid: true}
			folder.UserID = folderParams[folderNumber].UserID
		} else {
			folder.ParentFolder = uuid.NullUUID{Valid: false}
		}
		isDeck := gofakeit.Bool()
		if isDeck {
			format := gofakeit.RandomString([]string{"Commander", "Standard", "Modern", "Pioneer", "Legacy"})
			folderType := gofakeit.RandomString([]string{"Main", "Sideboard", "Considering", "Attractions"})
			folder.Format = db.NullString{String: format, Valid: true}
			folder.FolderType = db.NullString{String: folderType, Valid: true}
			folder.Bracket = db.NullInt64{Int64: int64(gofakeit.IntRange(1, 5)), Valid: true}
		} else {
			folder.Format = db.NullString{Valid: false}
			folder.FolderType = db.NullString{Valid: false}
			folder.Bracket = db.NullInt64{Valid: false}
		}
		collectionVersion := 1
		for _, user := range users {
			if user.UserID == folder.UserID {
				collectionVersion = int(user.CollectionVersion)
			}
		}
		folder.VersionAt = int64(gofakeit.IntRange(1, collectionVersion))
		folderParams = append(folderParams, dbqueries.CreateFolderParams(folder))
	}
	return &folderParams, nil
}

func createDummyCEParams(amount int, users []dbqueries.CreateUserParams, folders []dbqueries.CreateFolderParams) (*[]dbqueries.CreateCollectionEntryParams, error) {
	var ceParams []dbqueries.CreateCollectionEntryParams
	for range amount {
		ce := dummyCollectionEntry{}
		err := gofakeit.Struct(&ce)
		if err != nil {
			return &ceParams, err
		}
		ceUUID, err := uuid.NewV7()
		if err != nil {
			return &ceParams, err
		}
		ce.CollectionEntryID = ceUUID
		isInFolder := gofakeit.Bool()
		if isInFolder {
			folderNumber := gofakeit.Number(0, len(folders)-1)
			ce.FolderID = uuid.NullUUID{UUID: folders[folderNumber].FolderID, Valid: true}
			ce.UserID = folders[folderNumber].UserID
		} else {
			ce.FolderID = uuid.NullUUID{Valid: false}
			userNumber := gofakeit.Number(0, len(users)-1)
			ce.UserID = users[userNumber].UserID
		}
		collectionVersion := 1
		for _, user := range users {
			if user.UserID == ce.UserID {
				collectionVersion = int(user.CollectionVersion)
			}
		}
		ce.VersionAt = int64(gofakeit.IntRange(1, collectionVersion))
		ceParams = append(ceParams, dbqueries.CreateCollectionEntryParams(ce))
	}
	return &ceParams, nil
}
