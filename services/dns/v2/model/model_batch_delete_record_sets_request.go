package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchDeleteRecordSetsRequest Request Object
type BatchDeleteRecordSetsRequest struct {
	Body *BatchDeleteRecordSetsRequestBody `json:"body,omitempty"`
}

func (o BatchDeleteRecordSetsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteRecordSetsRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteRecordSetsRequest", string(data)}, " ")
}
