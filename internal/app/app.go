package app

import (
	"net/http"

	"github.com/ink-pwd/ExchangeKeeper/internal/config"
	delgrpc "github.com/ink-pwd/ExchangeKeeper/internal/delivery/grpc"
	delhttp "github.com/ink-pwd/ExchangeKeeper/internal/delivery/http"
	"github.com/ink-pwd/ExchangeKeeper/internal/pb"
	"github.com/ink-pwd/ExchangeKeeper/internal/provider/frankfurter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	cfg *config.Config
}

func NewApp(cfg *config.Config) *App {
	return &App{
		cfg: cfg,
	}
}

func (a *App) Run() error {
	var (
		err         error
		mux         *http.ServeMux
		conn        *grpc.ClientConn
		c           pb.CacheClient
		handlerGrpc *delgrpc.GrpcHandler
		frank       *frankfurter.FrankfurterProvider
		handlerHttp *delhttp.HttpHandler
		server      http.Server
	)

	mux = http.NewServeMux()

	/*
		Создаем незащищенное grpc соединение
	*/
	conn, err = grpc.NewClient(a.cfg.Port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	c = pb.NewCacheClient(conn)

	handlerGrpc = delgrpc.NewGrpcHandler(c)

	frank = frankfurter.NewFrankfurterProvider()

	handlerHttp = delhttp.NewHttpHandler(handlerGrpc, frank)
	mux.HandleFunc("/exchange", handlerHttp.Exchange)
	server = http.Server{
		Addr:    a.cfg.Addr,
		Handler: mux,
	}
	err = server.ListenAndServe()
	return err
}
