package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateCustomLineRequest Request Object
type CreateCustomLineRequest struct {
	Body *CreateCustomLineRequestBody `json:"body,omitempty"`
}

func (o CreateCustomLineRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateCustomLineRequest struct{}"
	}

	return strings.Join([]string{"CreateCustomLineRequest", string(data)}, " ")
}
