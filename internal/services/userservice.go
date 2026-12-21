package services

import (
	"context"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/go-chi/jwtauth/v5"
	dbqueries "github.com/joshey40/database_aethervault/internal/db/gen"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"go.uber.org/zap"
)

type Authservice interface {
	CheckJWT(ctx context.Context) (int64, int64, error)
}

type UserService struct {
	Queries   *dbqueries.Queries
	TokenAuth *jwtauth.JWTAuth
}

func NewUserService(queries *dbqueries.Queries, tokenAuth *jwtauth.JWTAuth) *UserService {
	return &UserService{
		Queries:   queries,
		TokenAuth: tokenAuth,
	}
}

func (s *UserService) CreateUser(ctx context.Context, username string, passwd string, role int64, deviceName string) (string, error) {

	// check if username is legal
	if strings.Contains(username, " ") || len(username) == 0 {
		return "", ErrIllegalUserName
	}

	// check if password is legal
	if strings.Contains(passwd, " ") || len(passwd) < 8 {
		return "", ErrIllegalPasswd
	}

	// check if user already exists
	_, err := s.Queries.GetUserByName(ctx, username)
	if err == nil {
		return "", ErrUserAlreadyExists
	}

	// create password hash
	hash, err := argon2id.CreateHash(passwd, argon2id.DefaultParams)
	if err != nil {
		zap.L().Error("could not generate PW hash", zap.String("passwd entered", passwd), zap.Error(err))
		return "", ErrInternal
	}

	// create user
	userParams := dbqueries.CreateUserParams{
		Username:          username,
		Pwhash:            hash,
		Role:              role,
		CollectionVersion: 0,
	}
	user, err := s.Queries.CreateUser(ctx, userParams)
	if err != nil {
		zap.L().Error("could not create user", zap.Error(err))
		return "", ErrInternal
	}

	// create device
	deviceParams := dbqueries.CreateDeviceParams{
		UserID:     user.UserID,
		LastSeen:   time.Now().UnixMilli(),
		DeviceName: deviceName,
	}
	device, err := s.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("could not create device", zap.Error(err))
		return "", ErrInternal
	}

	// create JWT
	_, tokenString, _ := s.TokenAuth.Encode(map[string]interface{}{"user_id": user.UserID, "device_id": device.DeviceID})

	return tokenString, nil
}

func (s *UserService) LoginUser(ctx context.Context, username string, passwd string, deviceName string) (string, error) {
	// get user
	user, err := s.Queries.GetUserByName(ctx, username)
	if err != nil {
		zap.L().Warn("login tried for nonexisting user", zap.String("username", username), zap.Error(err))
		return "", ErrInvalidLoginData
	}

	// check password
	match, err := argon2id.ComparePasswordAndHash(passwd, user.Pwhash)
	if !match {
		zap.L().Warn("login attempt with wrong password", zap.String("username", username))
		return "", ErrInvalidLoginData
	}
	if err != nil {
		zap.L().Error("could not compare password to passwordhash", zap.Error(err))
		return "", ErrInternal
	}

	// create device
	deviceParams := dbqueries.CreateDeviceParams{
		UserID:     user.UserID,
		LastSeen:   time.Now().UnixMilli(),
		DeviceName: deviceName,
	}
	device, err := s.Queries.CreateDevice(ctx, deviceParams)
	if err != nil {
		zap.L().Error("could not create device", zap.Error(err))
		return "", ErrInternal
	}

	// create JWT
	_, tokenString, _ := s.TokenAuth.Encode(map[string]interface{}{"user_id": user.UserID, "device_id": device.DeviceID})

	return tokenString, nil
}

func (s *UserService) LogoutUser(ctx context.Context) error {
	_, _, deviceID, err := extractFromJWT(ctx)
	if err != nil {
		zap.L().Error("could not logout user")
		return err
	}

	err = s.Queries.DeleteDevice(ctx, deviceID)
	if err != nil {
		zap.L().Error("could not delete existing device", zap.Error(err))
		return ErrInternal
	}
	return nil
}

func (s *UserService) CheckJWT(ctx context.Context) (int64, int64, error) {
	_, userID, deviceID, err := extractFromJWT(ctx)
	if err != nil {
		return 0, 00, err
	}

	query := dbqueries.GetDeviceByIDAndUserIDParams{
		DeviceID: deviceID,
		UserID:   userID,
	}

	device, err := s.Queries.GetDeviceByIDAndUserID(ctx, query)
	if err != nil {
		zap.L().Warn("Device with this deviceID for user with this userID not found", zap.Int64("DeviceID", deviceID), zap.Int64("UserID", userID))
		return 0, 0, ErrDeviceNotFound
	}
	if device.UserID != userID {
		zap.L().Error("userID of jwt did not match userID of the provided device", zap.Int64("userID-jwt", userID), zap.Int64("userID-device", device.UserID))
		return 0, 0, ErrInternal
	}

	return userID, deviceID, nil
}

func extractFromJWT(ctx context.Context) (jwt.Token, int64, int64, error) {
	token, claims, err := jwtauth.FromContext(ctx)
	if err != nil {
		zap.L().Warn("JWT not valid or other error from verifier middleware", zap.Error(err))
		return nil, 0, 0, err
	}
	userfID, ok := claims["user_id"].(float64)
	if !ok {
		zap.L().Error("claims did not contain user_id or has wrong type")
		return nil, 0, 0, ErrInternal
	}
	userID := int64(userfID)
	if !ok {
		zap.L().Error("could not convert userID to int64")
		return nil, 0, 0, ErrInternal
	}
	devicefID, ok := claims["device_id"].(float64)
	if !ok {
		zap.L().Error("claims did not contain device_id or has wrong type")
		return nil, 0, 0, ErrInternal
	}
	deviceID := int64(devicefID)
	return token, userID, deviceID, nil
}
