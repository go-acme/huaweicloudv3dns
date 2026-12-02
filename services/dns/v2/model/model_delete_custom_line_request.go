package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// DeleteCustomLineRequest Request Object
type DeleteCustomLineRequest struct {

	// 自定义线路ID。
	LineId string `json:"line_id"`
}

func (o DeleteCustomLineRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteCustomLineRequest struct{}"
	}

	return strings.Join([]string{"DeleteCustomLineRequest", string(data)}, " ")
}
