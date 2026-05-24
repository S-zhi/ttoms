package common

import "fmt"

func (r *BaseResp) Error() string {
	return fmt.Sprintf("[%d:%s] %s", r.Code, r.Code.String(), r.Message)
}
