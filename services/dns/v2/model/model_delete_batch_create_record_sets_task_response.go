package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// DeleteBatchCreateRecordSetsTaskResponse Response Object
type DeleteBatchCreateRecordSetsTaskResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteBatchCreateRecordSetsTaskResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteBatchCreateRecordSetsTaskResponse struct{}"
	}

	return strings.Join([]string{"DeleteBatchCreateRecordSetsTaskResponse", string(data)}, " ")
}
