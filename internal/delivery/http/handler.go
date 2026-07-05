package http

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	delgrpc "github.com/ink-pwd/ExchangeKeeper/internal/delivery/grpc"
	"github.com/ink-pwd/ExchangeKeeper/internal/provider"
)

type ExchangeResponse struct {
	Rate float64 `json:"rate"`
}

type HttpHandler struct {
	hgRPC *delgrpc.GrpcHandler
	pr    provider.Provider
}

func NewHttpHandler(hgRPC *delgrpc.GrpcHandler, pr provider.Provider) *HttpHandler {
	return &HttpHandler{
		hgRPC: hgRPC,
		pr:    pr,
	}
}

func (h *HttpHandler) Exchange(w http.ResponseWriter, r *http.Request) {
	var (
		err           error
		currencyRegex *regexp.Regexp
		from          string
		to            string
		val           string
		rateFloat     float64
	)

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	currencyRegex = regexp.MustCompile(`^[A-Z]{3}$`)

	from = r.URL.Query().Get("from")
	to = r.URL.Query().Get("to")

	if !currencyRegex.MatchString(from) || !currencyRegex.MatchString(to) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	val, err = h.hgRPC.Get(from + to)
	if err != nil {
		rateFloat, err = h.pr.GetRate(from, to)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		/*
			Превращаем число в строку сохраняя исходную точность
			(все цифры после запятой)
		*/
		val = strconv.FormatFloat(rateFloat, 'f', -1, 64)
		/*
			Сохраняем кеш на 5 минут
		*/
		h.hgRPC.Set(from+to, val, 5)
	} else {
		rateFloat, err = strconv.ParseFloat(val, 64)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ExchangeResponse{Rate: rateFloat})
}
