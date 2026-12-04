package config

import (
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
	"github.com/spf13/viper"
)

type ScopesConfig struct {
	Admin               string
	ManageProjects      string
	ManageOrganizations string
	ManageUsers         string
}

func NewScopesConfig() *ScopesConfig {
	return &ScopesConfig{
		Admin:               utils.CoalesceString("selfcloud:admin", utils.Ptr(viper.GetString("scopes.admin"))),
		ManageProjects:      utils.CoalesceString("selfcloud:projects", utils.Ptr(viper.GetString("scopes.manage_projects"))),
		ManageOrganizations: utils.CoalesceString("selfcloud:organizations", utils.Ptr(viper.GetString("scopes.manage_organizations"))),
		ManageUsers:         utils.CoalesceString("selfcloud:users", utils.Ptr(viper.GetString("scopes.manage_users"))),
	}
}
