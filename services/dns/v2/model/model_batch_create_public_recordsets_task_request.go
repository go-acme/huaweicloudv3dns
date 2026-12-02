package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchCreatePublicRecordsetsTaskRequest Request Object
type BatchCreatePublicRecordsetsTaskRequest struct {
	Body *BatchCreatePublicRecordsetsTaskRequestBody `json:"body,omitempty"`
}

func (o BatchCreatePublicRecordsetsTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreatePublicRecordsetsTaskRequest struct{}"
	}

	return strings.Join([]string{"BatchCreatePublicRecordsetsTaskRequest", string(data)}, " ")
}
