package model

import (
	"github.com/go-acme/huaweicloudv3dns/core/utils"

	"strings"
)

type Ipaddresses struct {
	Ipaddress *IpaddressInfo `json:"ipaddress"`
}

func (o Ipaddresses) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Ipaddresses struct{}"
	}

	return strings.Join([]string{"Ipaddresses", string(data)}, " ")
}
