package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ShowPtrRequest Request Object
type ShowPtrRequest struct {

	// 反向解析ID。
	PtrId string `json:"ptr_id"`
}

func (o ShowPtrRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowPtrRequest struct{}"
	}

	return strings.Join([]string{"ShowPtrRequest", string(data)}, " ")
}
