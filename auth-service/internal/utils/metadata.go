package utils

import (
	"context"
	"strings"

	"google.golang.org/grpc/metadata"
)

// ExtractMetadata extracts user-agent and IP address from gRPC metadata.
// It handles headers passed from grpc-gateway.
func ExtractMetadata(ctx context.Context) (userAgent string, ipAddress string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "unknown", "unknown"
	}

	// Extract User-Agent
	// grpc-gateway typically passes it as grpcgateway-user-agent
	if ua := md.Get("grpcgateway-user-agent"); len(ua) > 0 {
		userAgent = ua[0]
	} else if ua := md.Get("user-agent"); len(ua) > 0 {
		userAgent = ua[0]
	} else {
		userAgent = "unknown"
	}

	// Extract IP Address
	// Check X-Forwarded-For (standard for proxies/LBs)
	if xff := md.Get("x-forwarded-for"); len(xff) > 0 {
		// x-forwarded-for can be a comma-separated list of IPs, the first is the client
		ips := strings.Split(xff[0], ",")
		ipAddress = strings.TrimSpace(ips[0])
	} else if xri := md.Get("x-real-ip"); len(xri) > 0 {
		ipAddress = xri[0]
	} else if grpcxff := md.Get("grpcgateway-x-forwarded-for"); len(grpcxff) > 0 {
		ips := strings.Split(grpcxff[0], ",")
		ipAddress = strings.TrimSpace(ips[0])
	} else {
		ipAddress = "unknown"
	}

	return userAgent, ipAddress
}
