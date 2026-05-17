package health

import "visa/util/constants"

// Response is returned by GET /health.
type Response struct {
	Status   string `json:"status" example:"ok"`
	Database string `json:"database" example:"ok"`
}

// NewResponse builds a health response from component status.
func NewResponse(dbOK bool) (Response, int) {
	if dbOK {
		return Response{
			Status:   constants.HealthStatusOK,
			Database: constants.DBStatusOK,
		}, 200
	}
	return Response{
		Status:   constants.HealthStatusDegraded,
		Database: constants.DBStatusUnavailable,
	}, 503
}
