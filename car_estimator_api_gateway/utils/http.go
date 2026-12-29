package utils

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log/slog"
	"net"
	"net/http"
)

var statusCodes = map[codes.Code]int{
	codes.OutOfRange: 422, codes.InvalidArgument: 400, codes.Unauthenticated: 401, codes.PermissionDenied: 403,
	codes.NotFound: 404, codes.AlreadyExists: 409, codes.FailedPrecondition: 412,
	codes.ResourceExhausted: 429, codes.Unavailable: 503, codes.DeadlineExceeded: 504, codes.Canceled: 408,
}

func HandleResponseErr(w http.ResponseWriter, logger *slog.Logger, msg string, err error) {
	rpc := status.Code(err)
	code, ok := statusCodes[rpc]
	if !ok {
		code = 500
	}
	logger.Warn("upstream call failed", "operation", msg, "code", rpc.String())
	http.Error(w, http.StatusText(code), code)
}

func GetClientIp(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
