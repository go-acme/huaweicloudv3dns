package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchCreateCombinedPublicRecordsetsTaskRequest Request Object
type BatchCreateCombinedPublicRecordsetsTaskRequest struct {
	Body *BatchCreateCombinedPublicRecordsetsTaskRequestBody `json:"body,omitempty"`
}

func (o BatchCreateCombinedPublicRecordsetsTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreateCombinedPublicRecordsetsTaskRequest struct{}"
	}

	return strings.Join([]string{"BatchCreateCombinedPublicRecordsetsTaskRequest", string(data)}, " ")
}
