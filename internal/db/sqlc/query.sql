------------- User ------------- 

-- name: ListUsers :many
SELECT * FROM Users
ORDER BY user_id;

-- name: CreateUser :one
INSERT INTO Users (
  username, pwhash, role, collection_version
) VALUES (
  sqlc.arg(username), sqlc.arg(pwhash), sqlc.arg(role), sqlc.arg(collection_version)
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

-- name: GetUserCollVer :one
SELECT collection_version FROM Users
WHERE user_id = sqlc.arg(user_id) LIMIT 1;

-- name: UpdateUserCollVer :exec
UPDATE Users
  set collection_version = sqlc.arg(collection_version)
WHERE user_id = sqlc.arg(user_id);

------------- Device -------------

-- name: ListDevices :many
SELECT * FROM Devices
ORDER BY device_id;

-- name: CreateDevice :one
INSERT INTO Devices (
  user_id, last_seen, device_name
) VALUES (
  sqlc.arg(user_id), sqlc.arg(last_seen), sqlc.arg(device_name)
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
  folder_name, parent_folder, is_private, color, format, description, bracket, user_id, version_at, folder_type, added_at, reference_id, deleted
) VALUES (
  sqlc.arg(folder_name), sqlc.arg(parent_folder), sqlc.arg(is_private), sqlc.arg(color), sqlc.arg(format), sqlc.arg(description), sqlc.arg(bracket), sqlc.arg(user_id), sqlc.arg(version_at), sqlc.arg(folder_type), sqlc.arg(added_at), sqlc.arg(reference_id), sqlc.arg(deleted)
) RETURNING *;

-- name: GetAllFoldersFromUser :many
SELECT * FROM Folders
WHERE user_id = sqlc.arg(user_id)
ORDER BY folder_id;

-- name: GetFolderByID :one
SELECT * FROM Folders
WHERE folder_id = sqlc.arg(folder_id);

-- name: GetAllFoldersFromUserWithVer :many
SELECT folder_name, parent_folder, is_private, color, format, description, bracket, user_id, version_at, folder_type, added_at, reference_id, deleted FROM Folders
WHERE user_id = sqlc.arg(user_id) AND version_at > sqlc.arg(user_version);

------------- CollectionEntry -------------

-- name: ListCEs :many
SELECT * FROM CollectionEntries
ORDER BY collection_entry_id;

-- name: CreateCE :one
INSERT INTO CollectionEntries (
  scryfall_id, is_proxy, is_altered, is_signed, quality, user_id, finish, folder_id, version_at, is_owned, added_at, reference_id, deleted
) VALUES (
  sqlc.arg(scryfall_id), sqlc.arg(is_proxy), sqlc.arg(is_altered), sqlc.arg(is_signed), sqlc.arg(quality), sqlc.arg(user_id), sqlc.arg(finish), sqlc.arg(folder_id), sqlc.arg(version_at), sqlc.arg(is_owned), sqlc.arg(added_at), sqlc.arg(reference_id), sqlc.arg(deleted)
) RETURNING *;

-- name: GetAllCEsFromUser :many
SELECT * FROM CollectionEntries
WHERE user_id = sqlc.arg(user_id)
ORDER BY collection_entry_id;

-- name: GetCEByID :one
SELECT * FROM  CollectionEntries
WHERE collection_entry_id = sqlc.arg(collection_entry_id);

-- name: GetAllCEsFromUserWithVer :many
SELECT scryfall_id, is_proxy, is_altered, is_signed, quality, user_id, finish, folder_id, version_at, is_owned, added_at, reference_id, deleted FROM CollectionEntries
WHERE user_id = sqlc.arg(user_id) AND version_at > sqlc.arg(user_version);

-- name: UpsertCE :one
INSERT INTO CollectionEntries (
  scryfall_id, is_proxy, is_altered, is_signed, quality, user_id, finish, folder_id, version_at, is_owned, added_at, reference_id, deleted
) VALUES (
  sqlc.arg(scryfall_id), sqlc.arg(is_proxy), sqlc.arg(is_altered), sqlc.arg(is_signed), sqlc.arg(quality), sqlc.arg(user_id), sqlc.arg(finish), sqlc.arg(folder_id), sqlc.arg(version_at), sqlc.arg(is_owned), sqlc.arg(added_at), sqlc.arg(reference_id), sqlc.arg(deleted)
) ON CONFLICT (reference_id) DO UPDATE SET 
  scryfall_id = excluded.scryfall_id,
  is_proxy = excluded.is_proxy,
  is_altered = excluded.is_altered,
  is_signed = excluded.is_signed,
  quality = excluded.quality,
  user_id = excluded.user_id, 
  finish = excluded.finish, 
  folder_id = excluded.folder_id, 
  version_at = excluded.version_at, 
  is_owned = excluded.is_owned, 
  added_at = excluded.added_at, 
  deleted = excluded.deleted
RETURNING *;