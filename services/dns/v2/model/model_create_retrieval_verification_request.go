package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateRetrievalVerificationRequest Request Object
type CreateRetrievalVerificationRequest struct {

	// 找回请求ID。
	Id string `json:"id"`
}

func (o CreateRetrievalVerificationRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalVerificationRequest struct{}"
	}

	return strings.Join([]string{"CreateRetrievalVerificationRequest", string(data)}, " ")
}
