package example

type svc struct{}

func NewService() Service {
	return &svc{}
}
