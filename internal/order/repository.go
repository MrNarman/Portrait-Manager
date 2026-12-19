package order

type OrderRepository interface {
	Save(o Order) error
	GetAll() ([]Order, error)
}
