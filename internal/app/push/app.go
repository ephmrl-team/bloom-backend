package push

type PushApp struct {
	devices PushDeviceRepo
	sender  Sender
}

func NewPushApp(devices PushDeviceRepo, sender Sender) *PushApp {
	return &PushApp{
		devices: devices,
		sender:  sender,
	}
}
