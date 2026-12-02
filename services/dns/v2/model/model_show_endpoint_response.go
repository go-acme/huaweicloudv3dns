package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

// ShowEndpointResponse Response Object
type ShowEndpointResponse struct {
	Endpoint       *EndpointResp `json:"endpoint,omitempty"`
	HttpStatusCode int           `json:"-"`
}

func (o ShowEndpointResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowEndpointResponse struct{}"
	}

	return strings.Join([]string{"ShowEndpointResponse", string(data)}, " ")
}
