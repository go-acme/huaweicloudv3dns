package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// BatchDeletePtrRecordsResponse Response Object
type BatchDeletePtrRecordsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o BatchDeletePtrRecordsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePtrRecordsResponse struct{}"
	}

	return strings.Join([]string{"BatchDeletePtrRecordsResponse", string(data)}, " ")
}
