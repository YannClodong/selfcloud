package database_errors

import "errors"

var ErrProjectNotFound = errors.New("project not found")
var ErrOrganizationNotFound = errors.New("organization not found")
var ErrUserNotFound = errors.New("user not found")

var ErrDuplicateProjectName = errors.New("duplicate project name")
var ErrDuplicateUserProjectHabilitation = errors.New("duplicate user project habilitation")
