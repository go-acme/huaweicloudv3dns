package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// UpdateCustomLineRequest Request Object
type UpdateCustomLineRequest struct {

	// 自定义线路ID。
	LineId string `json:"line_id"`

	Body *UpdateCustomLineRequestBody `json:"body,omitempty"`
}

func (o UpdateCustomLineRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCustomLineRequest struct{}"
	}

	return strings.Join([]string{"UpdateCustomLineRequest", string(data)}, " ")
}
