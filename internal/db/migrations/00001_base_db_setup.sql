-- +goose Up
CREATE TABLE Users (
	user_id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT UNIQUE NOT NULL,
	pwhash TEXT NOT NULL,
	role INTEGER NOT NULL,
	collection_version INTEGER NOT NULL
);

CREATE TABLE Devices (
	device_id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	last_seen INTEGER NOT NULL,
	device_name TEXT NOT NULL,
	FOREIGN KEY (user_id) REFERENCES Users(user_id)
);

CREATE TABLE CollectionEntries (
	collection_entry_id INTEGER PRIMARY KEY AUTOINCREMENT,
	scryfall_id TEXT NOT NULL,
	is_proxy INTEGER NOT NULL,
	is_altered INTEGER NOT NULL,
	is_signed INTEGER NOT NULL,
	quality INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	finish INTEGER NOT NULL,
	folder_id TEXT,
	version_at INTEGER NOT NULL,
	is_owned INTEGER NOT NULL,
	added_at INTEGER NOT NULL,
	reference_id TEXT UNIQUE NOT NULL,
	deleted INTEGER NOT NULL,
	FOREIGN KEY (user_id) REFERENCES Users(user_id),
	FOREIGN KEY (folder_id) REFERENCES Folders(reference_id)
);
CREATE TABLE Folders (
	folder_id INTEGER PRIMARY KEY AUTOINCREMENT,
	folder_name TEXT NOT NULL,
	parent_folder TEXT,
	is_private INTEGER NOT NULL,
	color TEXT NOT NULL,
	format TEXT,
	description TEXT NOT NULL,
	bracket INTEGER,
	user_id INTEGER NOT NULL,
	version_at INTEGER NOT NULL,
	folder_type TEXT NOT NULL,
	added_at INTEGER NOT NULL,
	reference_id TEXT UNIQUE NOT NULL,
	deleted INTEGER NOT NULL,
	FOREIGN KEY (parent_folder) REFERENCES Folders(reference_id),
	FOREIGN KEY (user_id) REFERENCES Users(user_id)
);

-- +goose Down
DROP TABLE Folders;
DROP TABLE CollectionEntries;
DROP TABLE Devices;
DROP TABLE Users;
