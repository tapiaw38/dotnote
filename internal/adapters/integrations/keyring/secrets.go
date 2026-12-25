package keyring

//go:generate mockgen -source=secrets.go -destination=mocks/secrets_mock.go -package=mocks

type Secrets interface {
	Get(id string) (string, error)
	Set(id, value string) error
	Delete(id string) error
}
