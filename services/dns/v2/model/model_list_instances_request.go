package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ListInstancesRequest Request Object
type ListInstancesRequest struct {
	Body *ListInstancesRequestBody `json:"body,omitempty"`
}

func (o ListInstancesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListInstancesRequest struct{}"
	}

	return strings.Join([]string{"ListInstancesRequest", string(data)}, " ")
}
