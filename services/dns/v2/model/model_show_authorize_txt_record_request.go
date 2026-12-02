package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ShowAuthorizeTxtRecordRequest Request Object
type ShowAuthorizeTxtRecordRequest struct {

	// 待创建的子域名。
	ZoneName string `json:"zone_name"`
}

func (o ShowAuthorizeTxtRecordRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAuthorizeTxtRecordRequest struct{}"
	}

	return strings.Join([]string{"ShowAuthorizeTxtRecordRequest", string(data)}, " ")
}
