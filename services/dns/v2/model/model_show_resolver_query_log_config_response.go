package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ShowResolverQueryLogConfigResponse Response Object
type ShowResolverQueryLogConfigResponse struct {
	ResolverQueryLogConfig *ResolverQueryLogConfig `json:"resolver_query_log_config,omitempty"`
	HttpStatusCode         int                     `json:"-"`
}

func (o ShowResolverQueryLogConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowResolverQueryLogConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowResolverQueryLogConfigResponse", string(data)}, " ")
}
