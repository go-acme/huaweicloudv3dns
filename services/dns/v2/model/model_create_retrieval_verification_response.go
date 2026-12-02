package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateRetrievalVerificationResponse Response Object
type CreateRetrievalVerificationResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o CreateRetrievalVerificationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalVerificationResponse struct{}"
	}

	return strings.Join([]string{"CreateRetrievalVerificationResponse", string(data)}, " ")
}
