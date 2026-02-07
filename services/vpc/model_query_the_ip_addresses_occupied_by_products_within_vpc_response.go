package vpc

type QueryTheIpAddressesOccupiedByProductsWithinVpcResponse struct {
	PageNo     *int32        `json:"pageNo,omitempty"`
	PageSize   *int32        `json:"pageSize,omitempty"`
	TotalCount *int32        `json:"totalCount,omitempty"`
	Result     []*ResourceIp `json:"result,omitempty"`
}
