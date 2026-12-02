package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// AssociateResolverRuleRouterRequest Request Object
type AssociateResolverRuleRouterRequest struct {

	// 转发规则ID。
	ResolverruleId string `json:"resolverrule_id"`

	Body *AssociateOrDisassociateRouterWithRuleRequestBody `json:"body,omitempty"`
}

func (o AssociateResolverRuleRouterRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateResolverRuleRouterRequest struct{}"
	}

	return strings.Join([]string{"AssociateResolverRuleRouterRequest", string(data)}, " ")
}
