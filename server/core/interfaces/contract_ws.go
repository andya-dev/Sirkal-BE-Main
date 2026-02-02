package interfaces

type RealtimeGateway interface {
	SendTo(userID string, message []byte)
}
