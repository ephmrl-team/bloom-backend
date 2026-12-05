package push

type PushHandler struct {
	pushApp PushApp
}

func NewPushHandler(pushApp PushApp) *PushHandler {
	return &PushHandler{
		pushApp: pushApp,
	}
}
