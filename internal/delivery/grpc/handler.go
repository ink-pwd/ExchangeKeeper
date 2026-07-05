package grpc

import (
	"context"

	"github.com/ink-pwd/ExchangeKeeper/internal/pb"
)

type GrpcHandler struct {
	c pb.CacheClient
}

func NewGrpcHandler(c pb.CacheClient) *GrpcHandler {
	return &GrpcHandler{
		c: c,
	}
}

func (g *GrpcHandler) Get(key string) (string, error) {
	var (
		err error
		ctx context.Context
		req pb.GetRequest
		res *pb.GetResponse
	)
	req = pb.GetRequest{
		Key: key,
	}
	ctx = context.Background()
	res, err = g.c.Get(ctx, &req)
	if err != nil {
		return "", err
	}
	return res.Value, nil
}

func (g *GrpcHandler) Set(key string, val string, ttl int64) (bool, error) {
	var (
		err error
		ctx context.Context
		req pb.SetRequest
	)
	req = pb.SetRequest{
		Key:   key,
		Value: val,
		Ttl:   ttl,
	}
	ctx = context.Background()
	_, err = g.c.Set(ctx, &req)
	if err != nil {
		return false, err
	}
	return true, nil
}
