package localapi

//go:generate mockgen -source=server.go -destination=mocks/server_mock.go -package=mocks

type Server interface {
	Start(port int) error
	Stop() error
	Address() string
	Token() string
	SetToken(token string)
	SetReadOnly(readOnly bool)
}
