package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ListBatchOperationTasksResponse Response Object
type ListBatchOperationTasksResponse struct {

	// 批量操作任务列表。
	Tasks *[]ListBatchOperationTasksItem `json:"tasks,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListBatchOperationTasksResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBatchOperationTasksResponse struct{}"
	}

	return strings.Join([]string{"ListBatchOperationTasksResponse", string(data)}, " ")
}
