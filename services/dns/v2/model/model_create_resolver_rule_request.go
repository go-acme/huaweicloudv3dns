package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateResolverRuleRequest Request Object
type CreateResolverRuleRequest struct {
	Body *CreateResolverRuleRequestBody `json:"body,omitempty"`
}

func (o CreateResolverRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResolverRuleRequest struct{}"
	}

	return strings.Join([]string{"CreateResolverRuleRequest", string(data)}, " ")
}
