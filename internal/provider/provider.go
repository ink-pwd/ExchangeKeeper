package provider

type Provider interface {
	GetRate(from, to string) (float64, error)
}
