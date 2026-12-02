package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateAuthorizeTxtRecordRequest Request Object
type CreateAuthorizeTxtRecordRequest struct {
	Body *CreateAuthorizeTxtRecordRequestBody `json:"body,omitempty"`
}

func (o CreateAuthorizeTxtRecordRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAuthorizeTxtRecordRequest struct{}"
	}

	return strings.Join([]string{"CreateAuthorizeTxtRecordRequest", string(data)}, " ")
}
