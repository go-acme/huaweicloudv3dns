package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// DisassociateEndpointIpaddressResponse Response Object
type DisassociateEndpointIpaddressResponse struct {
	Endpoint       *EndpointResp `json:"endpoint,omitempty"`
	HttpStatusCode int           `json:"-"`
}

func (o DisassociateEndpointIpaddressResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DisassociateEndpointIpaddressResponse struct{}"
	}

	return strings.Join([]string{"DisassociateEndpointIpaddressResponse", string(data)}, " ")
}
