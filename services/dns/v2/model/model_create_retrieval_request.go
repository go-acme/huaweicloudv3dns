package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// CreateRetrievalRequest Request Object
type CreateRetrievalRequest struct {
	Body *CreateRetrievalRequestBody `json:"body,omitempty"`
}

func (o CreateRetrievalRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalRequest struct{}"
	}

	return strings.Join([]string{"CreateRetrievalRequest", string(data)}, " ")
}
