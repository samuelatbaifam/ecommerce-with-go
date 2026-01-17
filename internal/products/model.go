package products

type ProductUnitofMeasure struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ProductCategory struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`

	UnitOfMeasure ProductUnitofMeasure `json:"unit_of_measure"`
	Category      ProductCategory      `json:"category"`
}
