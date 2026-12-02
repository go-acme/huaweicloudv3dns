package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

type CreateRetrievalRequestBody struct {

	// 公网域名。
	ZoneName *string `json:"zone_name,omitempty"`
}

func (o CreateRetrievalRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalRequestBody struct{}"
	}

	return strings.Join([]string{"CreateRetrievalRequestBody", string(data)}, " ")
}
