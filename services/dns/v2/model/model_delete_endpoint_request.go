package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// DeleteEndpointRequest Request Object
type DeleteEndpointRequest struct {

	// 终端节点ID。
	EndpointId string `json:"endpoint_id"`
}

func (o DeleteEndpointRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteEndpointRequest struct{}"
	}

	return strings.Join([]string{"DeleteEndpointRequest", string(data)}, " ")
}
