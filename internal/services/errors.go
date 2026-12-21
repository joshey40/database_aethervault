package services

import "errors"

var ErrInvalidRequest = errors.New("Invalid Request")
var ErrUserAlreadyExists = errors.New("The user already exists")
var ErrInternal = errors.New("Internal Error")
var ErrInvalidLoginData = errors.New("Username or password wrong")
var ErrDeviceNotFound = errors.New("Device was not found")
var ErrNegVersion = errors.New("A version cannot be negative")
var ErrInvalidPushData = errors.New("Format of Data wrong")
var ErrIllegalUserName = errors.New("This username is not allowed")
var ErrIllegalPasswd = errors.New("This password is not allowed")
var ErrWrongUser = errors.New("Object belongs to wrong user")
var ErrOutOfSync = errors.New("Server and user collection version do not match")
