package agentsocket

//go:generate mockgen -source=socket.go -destination=mocks/socket_mock.go -package=mocks

type Socket interface {
	Start() error
	Stop()
}
