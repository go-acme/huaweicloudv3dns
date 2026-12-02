package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

type AssociateOrDisassociateRouterWithRuleRequestBody struct {
	Router *RouterForRule `json:"router"`
}

func (o AssociateOrDisassociateRouterWithRuleRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateOrDisassociateRouterWithRuleRequestBody struct{}"
	}

	return strings.Join([]string{"AssociateOrDisassociateRouterWithRuleRequestBody", string(data)}, " ")
}
