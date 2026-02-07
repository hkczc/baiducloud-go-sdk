package vpc

type QueryVpcIntranetIpResponse struct {
	VpcPrivateIpAddresses []*VpcPrivateIpAddress `json:"vpcPrivateIpAddresses,omitempty"`
}
