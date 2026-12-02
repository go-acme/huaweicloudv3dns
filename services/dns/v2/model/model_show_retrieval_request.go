package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ShowRetrievalRequest Request Object
type ShowRetrievalRequest struct {

	// 公网域名。
	Name string `json:"name"`
}

func (o ShowRetrievalRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowRetrievalRequest struct{}"
	}

	return strings.Join([]string{"ShowRetrievalRequest", string(data)}, " ")
}
