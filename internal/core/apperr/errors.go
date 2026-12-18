package apperr

import "errors"

var DBConnectionAlreadyClosed = errors.New("database connection already closed")
var TaskAlreadyIsDone = errors.New("task already is done")
var TaskIsNotDoneYet = errors.New("task is not done yet")
var UnexpectedError = errors.New("unexpected error")
var TaskNotFound = errors.New("task not found")
var EnvMustNotBeEmpty = errors.New("environment variable must not be empty")
