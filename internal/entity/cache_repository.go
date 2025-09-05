package entity

type Cache interface {
	Get(string) (*Order, bool)
	Set(string, *Order)
	WarmUp(map[string]*Order)
}
