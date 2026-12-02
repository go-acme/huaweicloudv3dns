package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateResolverRuleResponse Response Object
type CreateResolverRuleResponse struct {
	ResolverRule   *ResolverRuleParam `json:"resolver_rule,omitempty"`
	HttpStatusCode int                `json:"-"`
}

func (o CreateResolverRuleResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResolverRuleResponse struct{}"
	}

	return strings.Join([]string{"CreateResolverRuleResponse", string(data)}, " ")
}
