package client

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// WithTLS verifies the auth service against the CA in caFile.
func WithTLS(caFile string) (grpc.DialOption, error) {
	creds, err := credentials.NewClientTLSFromFile(caFile, "")
	if err != nil {
		return nil, fmt.Errorf("client: load ca certificate: %w", err)
	}

	return grpc.WithTransportCredentials(creds), nil
}
