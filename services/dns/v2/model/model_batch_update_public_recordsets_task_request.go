package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchUpdatePublicRecordsetsTaskRequest Request Object
type BatchUpdatePublicRecordsetsTaskRequest struct {
	Body *BatchUpdatePublicRecordsetsTaskRequestBody `json:"body,omitempty"`
}

func (o BatchUpdatePublicRecordsetsTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdatePublicRecordsetsTaskRequest struct{}"
	}

	return strings.Join([]string{"BatchUpdatePublicRecordsetsTaskRequest", string(data)}, " ")
}
