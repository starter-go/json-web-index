package jwi

type VO struct {

	// JWI 协议(格式)的版本,目前固定为 "1"
	Version string `json:"version"`

	Services []*ServiceDTO `json:"services"`
}
