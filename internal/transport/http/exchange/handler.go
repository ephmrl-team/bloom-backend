package exchange

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

type ExchangeHandler struct {
	exchangeApp ExchangeApp
	wsHub       *types.Hub
}

func NewExchangeHandler(exchangeApp ExchangeApp) *ExchangeHandler {
	return &ExchangeHandler{
		exchangeApp: exchangeApp,
	}
}
