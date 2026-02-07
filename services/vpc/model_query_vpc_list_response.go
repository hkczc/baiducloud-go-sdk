package vpc

type QueryVpcListResponse struct {
	Marker      *string `json:"marker,omitempty"`
	IsTruncated *bool   `json:"isTruncated,omitempty"`
	NextMarker  *string `json:"nextMarker,omitempty"`
	MaxKeys     *int32  `json:"maxKeys,omitempty"`
	Vpcs        []*Vpc  `json:"vpcs,omitempty"`
}
