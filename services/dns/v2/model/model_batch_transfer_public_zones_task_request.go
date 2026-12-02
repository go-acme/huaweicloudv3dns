package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchTransferPublicZonesTaskRequest Request Object
type BatchTransferPublicZonesTaskRequest struct {
	Body *BatchTransferPublicZonesTaskRequestBody `json:"body,omitempty"`
}

func (o BatchTransferPublicZonesTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchTransferPublicZonesTaskRequest struct{}"
	}

	return strings.Join([]string{"BatchTransferPublicZonesTaskRequest", string(data)}, " ")
}
