package pump

type Driver interface {
	Start(id string) error
	Stop(id string) error
	SetSpeed(id string, speed float64) error
}
