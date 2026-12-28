package tests

import (
	"bufio"
	"context"
	"database/sql"
	"os"
	"slices"

	"github.com/alexedwards/argon2id"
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
	Username          string `fake:"-"`
	Pwhash            string `fake:"-"`
	Role              int64  `fake:"{number:0,1}"`
	CollectionVersion int64  `fake:"{number:0,999}"`
}

type dummyDevice struct {
	UserID     int64  `fake:"-"`
	LastSeen   int64  `fake:"{number:1790000000, 1799999999}"`
	DeviceName string `fake:"{productname}"`
}

type dummyFolder struct {
	FolderName   string        `fake:"{name}"`
	ParentFolder db.NullString `fake:"-"`
	IsPrivate    int64         `fake:"{number:0,1}"`
	Color        string        `fake:"{regex:[abcdef0123456789]{6}}"`
	Format       db.NullString `fake:"-"`
	Description  string        `fake:"{productdescription}"`
	Bracket      db.NullInt64  `fake:"-"`
	UserID       int64         `fake:"-"`
	VersionAt    int64         `fake:"-"`
	FolderType   string        `fake:"-"`
	AddedAt      int64         `fake:"{number:1790000000, 1799999999}"`
	ReferenceID  string        `fake:"-"`
	Deleted      int64         `fake:"{number:0,0}"`
}

type dummyCollectionEntry struct {
	ScryfallID  string        `fake:"-"`
	IsProxy     int64         `fake:"{number:0,1}"`
	IsAltered   int64         `fake:"{number:0,1}"`
	IsSigned    int64         `fake:"{number:0,1}"`
	Quality     int64         `fake:"{number:0,5}"`
	UserID      int64         `fake:"-"`
	Finish      int64         `fake:"{number:0,2}"`
	FolderID    db.NullString `fake:"-"`
	VersionAt   int64         `fake:"-"`
	IsOwned     int64         `fake:"{number:0,1}"`
	AddedAt     int64         `fake:"{number:1790000000, 1799999999}"`
	ReferenceID string        `fake:"-"`
	Deleted     int64         `fake:"{number:0,1}"`
}

func (d *DummyData) CreateData() {
	zap.L().Debug("Start creating dummy data. Please hold the lion...")
	err := gofakeit.Seed(420)
	if err != nil {
		zap.L().Error("Could not generate gofakeit seed", zap.Error(err))
		return
	}
	ctx := context.Background()

	hash, err := argon2id.CreateHash("CoolPasswd", argon2id.DefaultParams)
	if err != nil {
		zap.L().Error("Could not generate passwd hash", zap.Error(err))
		return
	}
	userParams := dbqueries.CreateUserParams{
		Username:          "CoolGuy",
		Pwhash:            hash,
		Role:              0,
		CollectionVersion: 3,
	}
	user, err := d.Queries.CreateUser(ctx, userParams)
	if err != nil {
		zap.L().Error("Could not create user", zap.Error(err))
		return
	}

	deviceParams := dbqueries.CreateDeviceParams{
		UserID:     user.UserID,
		LastSeen:   1234,
		DeviceName: "CoolDevice",
	}
	_, err = d.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("Could not create Device", zap.Error(err))
		return
	}

	folderParams1 := dbqueries.CreateFolderParams{
		FolderName:   "CoolFolder1",
		ParentFolder: db.NullString{Valid: false},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{Valid: false},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{Valid: false},
		UserID:       user.UserID,
		VersionAt:    1,
		FolderType:   "Folder",
		AddedAt:      4321,
		ReferenceID:  "reference1",
	}
	folder1, err := d.Queries.CreateFolder(ctx, folderParams1)
	if err != nil {
		zap.L().Error("Could not create folder 1", zap.Error(err))
		return
	}

	folderParams2 := dbqueries.CreateFolderParams{
		FolderName:   "CoolFolder2",
		ParentFolder: db.NullString{String: folder1.ReferenceID, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{},
		Description:  "A very cool Folder",
		Bracket:      db.NullInt64{},
		UserID:       user.UserID,
		VersionAt:    3,
		FolderType:   "Folder",
		AddedAt:      4321,
		ReferenceID:  "reference2",
	}

	folderParams3 := dbqueries.CreateFolderParams{
		FolderName:   "Cool Deck",
		ParentFolder: db.NullString{String: folder1.ReferenceID, Valid: true},
		IsPrivate:    0,
		Color:        "aabbcc",
		Format:       db.NullString{String: "Commander", Valid: true},
		Description:  "A very cool Deck",
		Bracket:      db.NullInt64{Int64: 3, Valid: true},
		UserID:       user.UserID,
		VersionAt:    2,
		FolderType:   "Folder",
		AddedAt:      4321,
		ReferenceID:  "reference3",
	}

	ceParams := dbqueries.CreateCollectionEntryParams{
		ScryfallID:  "scryfallID",
		IsProxy:     0,
		IsAltered:   0,
		IsSigned:    0,
		Quality:     3,
		UserID:      user.UserID,
		Finish:      1,
		FolderID:    db.NullString{String: folder1.ReferenceID, Valid: true},
		VersionAt:   1,
		IsOwned:     1,
		AddedAt:     12345,
		ReferenceID: "referenceCollectionEntry",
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

	// mass dummy data generation
	dummyUserParams, err := createDummyUserParams(d.Config.DevOptions.NumUsers, d.Config.DevOptions.DefaultPasswd)
	if err != nil {
		zap.L().Error("Could not create collection user params", zap.Error(err))
		return
	}
	var createdUser []dbqueries.User
	tx1, err := d.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	defer tx1.Rollback()
	qtx := d.Queries.WithTx(tx1)
	if err != nil {
		zap.L().Error("Could not start transaction", zap.Error(err))
		return
	}
	for _, param := range *dummyUserParams {
		usr, err := qtx.CreateUser(ctx, param)
		if err != nil {
			zap.L().Error("Could not create user", zap.Error(err))
			return
		}
		createdUser = append(createdUser, usr)
	}
	tx1.Commit()
	dummyDeviceParams, err := createDummyDeviceParams(d.Config.DevOptions.NumDevices, createdUser)
	if err != nil {
		zap.L().Error("Could not create collection device params", zap.Error(err))
		return
	}
	dummyFolderParams, err := createDummyFolderParams(d.Config.DevOptions.NumFolders, createdUser)
	if err != nil {
		zap.L().Error("Could not create collection folder params", zap.Error(err))
		return
	}
	var createdFolders []dbqueries.Folder
	tx2, err := d.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	defer tx2.Rollback()
	qtx = d.Queries.WithTx(tx2)
	if err != nil {
		zap.L().Error("Could not start transaction", zap.Error(err))
		return
	}
	for _, param := range *dummyFolderParams {
		folder, err := qtx.CreateFolder(ctx, param)
		if err != nil {
			zap.L().Error("Could not create folder", zap.Error(err))
			return
		}
		createdFolders = append(createdFolders, folder)
	}
	tx2.Commit()

	dummyCEParams, err := createDummyCEParams(d.Config.DevOptions.NumCEs, createdUser, createdFolders)
	if err != nil {
		zap.L().Error("Could not create collection entry params", zap.Error(err))
		return
	}
	tx3, err := d.DB.BeginTx(ctx, &sql.TxOptions{Isolation: 0})
	defer tx3.Rollback()
	qtx = d.Queries.WithTx(tx3)
	if err != nil {
		zap.L().Error("Could not start transaction", zap.Error(err))
		return
	}
	for _, param := range *dummyDeviceParams {
		_, err = qtx.CreateDevice(ctx, param)
		if err != nil {
			zap.L().Error("Could not create device", zap.Error(err))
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
	tx3.Commit()
	zap.L().Sugar().Debugf("Number of users: %d", len(*dummyUserParams))
	for i, param := range *dummyUserParams {
		zap.L().Sugar().Debugf("User: %d  Username: %s", i, param.Username)
	}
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

func createDummyDeviceParams(amount int, users []dbqueries.User) (*[]dbqueries.CreateDeviceParams, error) {
	var deviceParams []dbqueries.CreateDeviceParams
	for range amount {
		device := dummyDevice{}
		err := gofakeit.Struct(&device)
		if err != nil {
			return &deviceParams, err
		}

		userNumber := gofakeit.Number(0, len(users)-1)
		device.UserID = users[userNumber].UserID
		deviceParams = append(deviceParams, dbqueries.CreateDeviceParams(device))
	}
	return &deviceParams, nil
}

func createDummyFolderParams(amount int, users []dbqueries.User) (*[]dbqueries.CreateFolderParams, error) {
	var folderParams []dbqueries.CreateFolderParams
	var deckIndices map[int]int = make(map[int]int)
	var numFolders int = 0
	var totalFreeSubDecks = 0
	var subDeckTypes []string = []string{"Main", "Sideboard", "Commander", "Considering", "Companion", "Planes", "Schemes", "Dungeon", "Attractions", "Contraptions", "Stickers"}
	var referenceIDs []string

	for range amount {
		// base initialization
		folder := dummyFolder{}
		err := gofakeit.Struct(&folder)
		if err != nil {
			return &folderParams, err
		}

		// determine type of deck
		hasParent := gofakeit.Bool()
		isDeck := gofakeit.Bool()
		isSubDeck := false
		if isDeck && totalFreeSubDecks > 0 {
			isSubDeck = gofakeit.Bool()
		}
		parentDeckIndex := 0

		if hasParent && numFolders > 0 && !isSubDeck {
			searching := true
			for searching {
				folderNumber := gofakeit.Number(0, len(folderParams)-1)
				parentFolderType := folderParams[folderNumber].FolderType
				if parentFolderType == "Folder" && !isSubDeck {
					folder.ParentFolder = db.NullString{String: folderParams[folderNumber].ReferenceID, Valid: true}
					folder.UserID = folderParams[folderNumber].UserID
					searching = false
				}
			}
		} else if isSubDeck {
			for index, amount := range deckIndices {
				if amount > 0 {
					parentDeckIndex = index
					deckIndices[index] -= 1
					break
				}
			}
			folder.ParentFolder = db.NullString{String: folderParams[parentDeckIndex].ReferenceID, Valid: true}
			folder.UserID = folderParams[parentDeckIndex].UserID
		} else {
			folder.ParentFolder = db.NullString{Valid: false}
			userNumber := gofakeit.Number(0, len(users)-1)
			folder.UserID = users[userNumber].UserID
		}

		if isDeck || isSubDeck {
			if isSubDeck {
				folder.Format = db.NullString{Valid: false}
				folder.FolderType = subDeckTypes[len(subDeckTypes)-deckIndices[parentDeckIndex]-1]
				folder.Bracket = db.NullInt64{Valid: false}
			} else {
				deckIndices[len(folderParams)] = len(subDeckTypes) - 1
				format := gofakeit.RandomString([]string{"standard", "future", "historic", "timeless", "gladiator", "pioneer", "modern", "legacy", "pauper", "vintage", "penny", "commander", "oathbreaker", "standardbrawl", "brawl", "competitivebrawl", "alchemy", "paupercommander", "duel", "oldschool", "premodern", "predh", "tlr"})
				folder.FolderType = "Deck"
				folder.Format = db.NullString{String: format, Valid: true}
				folder.Bracket = db.NullInt64{Int64: int64(gofakeit.IntRange(1, 5)), Valid: true}
			}
		} else {
			numFolders += 1
			folder.Format = db.NullString{Valid: false}
			folder.FolderType = "Folder"
			folder.Bracket = db.NullInt64{Valid: false}
		}
		collectionVersion := 1
		for _, user := range users {
			if user.UserID == folder.UserID {
				collectionVersion = int(user.CollectionVersion)
			}
		}
		folder.VersionAt = int64(gofakeit.IntRange(1, collectionVersion))

		searching := true
		for searching {
			referenceID := gofakeit.ID()
			if slices.Contains(referenceIDs, referenceID) {
				continue
			} else {
				folder.ReferenceID = referenceID
				searching = false
			}

		}
		folderParams = append(folderParams, dbqueries.CreateFolderParams(folder))
	}
	return &folderParams, nil
}

func createDummyCEParams(amount int, users []dbqueries.User, folders []dbqueries.Folder) (*[]dbqueries.CreateCollectionEntryParams, error) {
	var ceParams []dbqueries.CreateCollectionEntryParams
	var referenceIDs []string
	scryfallPath := "internal/tests/scryfall_ids.txt"
	file, err := os.Open(scryfallPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var ids []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		ids = append(ids, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		return nil, err
	}

	for range amount {
		ce := dummyCollectionEntry{}
		err := gofakeit.Struct(&ce)
		if err != nil {
			return &ceParams, err
		}
		numID := gofakeit.IntRange(0, len(ids)-1)
		ce.ScryfallID = ids[numID]

		isInFolder := gofakeit.Bool()
		if isInFolder {
			folderNumber := gofakeit.Number(0, len(folders)-1)
			ce.FolderID = db.NullString{String: folders[folderNumber].ReferenceID, Valid: true}
			ce.UserID = folders[folderNumber].UserID
		} else {
			ce.FolderID = db.NullString{Valid: false}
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

		searching := true
		for searching {
			referenceID := gofakeit.ID()
			if slices.Contains(referenceIDs, referenceID) {
				continue
			} else {
				ce.ReferenceID = referenceID
				searching = false
			}

		}
		ceParams = append(ceParams, dbqueries.CreateCollectionEntryParams(ce))
	}
	return &ceParams, nil
}
