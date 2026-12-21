package exchange

type ExchangeApp interface {
	StartSession() (string, error)
	ConsumeSession(roomID string) (bool, error)
}
