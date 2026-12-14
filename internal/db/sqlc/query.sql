------------- User ------------- 

-- name: ListUsers :many
SELECT * FROM Users
ORDER BY user_id;

-- name: CreateUser :one
INSERT INTO Users (
  user_id, username, pwhash, role, collection_version
) VALUES (
  sqlc.arg(user_id), sqlc.arg(username), sqlc.arg(pwhash), sqlc.arg(role), sqlc.arg(collection_version)
) RETURNING *;

-- name: GetUserByName :one
SELECT * FROM Users 
WHERE username = sqlc.arg(username) LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM Users 
WHERE user_id = sqlc.arg(user_id) LIMIT 1;

-- name: DeleteUser :exec
DELETE FROM Users
WHERE user_id = sqlc.arg(user_id);

-- name: UpdateUserPW :exec
UPDATE Users
  set pwhash = sqlc.arg(pwhash)
WHERE user_id = sqlc.arg(user_id);

------------- Device -------------

-- name: ListDevices :many
SELECT * FROM Devices
ORDER BY device_id;

-- name: CreateDevice :one
INSERT INTO Devices (
  device_id, user_id, last_seen, device_name
) VALUES (
  sqlc.arg(device_id), sqlc.arg(user_id), sqlc.arg(last_seen), sqlc.arg(device_name)
) RETURNING *;

-- name: GetAllDevicesFromUser :many
SELECT * FROM Devices
WHERE user_id = sqlc.arg(user_id)
ORDER BY device_id;

-- name: GetDeviceByID :one
SELECT * FROM Devices
WHERE device_id = sqlc.arg(device_id) LIMIT 1;

-- name: DeleteDevice :exec
DELETE FROM Devices
WHERE device_id = sqlc.arg(device_id);

-- name: GetDeviceByIDAndUserID :one
SELECT * FROM Devices
WHERE device_id = sqlc.arg(device_id) AND user_id = sqlc.arg(user_id) LIMIT 1;

------------- Folder -------------

-- name: ListFolders :many
SELECT * FROM Folders
ORDER BY folder_id;

-- name: CreateFolder :one
INSERT INTO Folders (
  folder_id, folder_name, parent_folder, is_private, color, format, description, bracket, user_id, version_at, folder_type, added_at
) VALUES (
  sqlc.arg(folder_id), sqlc.arg(folder_name), sqlc.arg(parent_folder), sqlc.arg(is_private), sqlc.arg(color), sqlc.arg(format), sqlc.arg(description), sqlc.arg(bracket), sqlc.arg(user_id), sqlc.arg(version_at), sqlc.arg(folder_type), sqlc.arg(added_at)
) RETURNING *;

-- name: GetAllFoldersFromUser :many
SELECT * FROM Folders
WHERE user_id = sqlc.arg(user_id)
ORDER BY folder_id;

-- name: GetFolderByID :one
SELECT * FROM Folders
WHERE folder_id = sqlc.arg(folder_id);

-- name: GetAllFoldersFromUserWithVer :many
SELECT * FROM Folders
WHERE user_id = sqlc.arg(user_id) AND version_at > sqlc.arg(user_version);

------------- CollectionEntry -------------

-- name: ListCollectionEntries :many
SELECT * FROM CollectionEntries
ORDER BY collection_entry_id;

-- name: CreateCollectionEntry :one
INSERT INTO CollectionEntries (
  collection_entry_id, scryfall_id, is_proxy, is_altered, is_signed, quality, user_id, finish, folder_id, version_at, is_owned, added_at
) VALUES (
  sqlc.arg(collection_entry_id), sqlc.arg(scryfall_id), sqlc.arg(is_proxy), sqlc.arg(is_altered), sqlc.arg(is_signed), sqlc.arg(quality), sqlc.arg(user_id), sqlc.arg(finish), sqlc.arg(folder_id), sqlc.arg(version_at), sqlc.arg(is_owned), sqlc.arg(added_at)
) RETURNING *;

-- name: GetAllCollectionEntriesFromUser :many
SELECT * FROM CollectionEntries
WHERE user_id = sqlc.arg(user_id)
ORDER BY collection_entry_id;

-- name: GetCollectionEntryByID :one
SELECT * FROM  CollectionEntries
WHERE collection_entry_id = sqlc.arg(collection_entry_id);

-- name: GetAllCollectionEntriesFromUserWithVer :many
SELECT * FROM CollectionEntries
WHERE user_id = sqlc.arg(user_id) AND version_at > sqlc.arg(user_version);