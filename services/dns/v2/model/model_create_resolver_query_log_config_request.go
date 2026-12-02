package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateResolverQueryLogConfigRequest Request Object
type CreateResolverQueryLogConfigRequest struct {
	Body *CreateResolverQueryLogConfigRequestBody `json:"body,omitempty"`
}

func (o CreateResolverQueryLogConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResolverQueryLogConfigRequest struct{}"
	}

	return strings.Join([]string{"CreateResolverQueryLogConfigRequest", string(data)}, " ")
}
