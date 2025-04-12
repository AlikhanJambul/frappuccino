package errorHandle

import "errors"

var (
	ItemNameExists     = errors.New("Item with this name alredy exists")
	ItemIdExists       = errors.New("Item with this ID alredy exists")
	ServerError        = errors.New("Error in server")
	DbError            = errors.New("Error in DB")
	ErrorFormatJson    = errors.New("Invalid format JSON")
	EmptyFile          = errors.New("Menu has not items")
	NotFoundID         = errors.New("Item with this ID does not exists ")
	ChangeID           = errors.New("You can't change ID item")
	PriceLessZero      = errors.New("Price is less than zero")
	QuantityLessZero   = errors.New("Quantity is less than zero")
	IdOrder            = errors.New("ID already exists")
	InventoryExists    = errors.New("Inventory already exists")
	MenuExists         = errors.New("Menu already exists")
	EmptyFileInventory = errors.New("Inventory has not items")
	OrderID            = errors.New("ID already exists")
	Ingred             = errors.New("Ingredients are missing")
	ChangeName         = errors.New("You can't update the name of customer")
	StatusExists       = errors.New("Status already close")
	DeleteOrder        = errors.New("You can't delete the order")
	EmptyQ             = errors.New("q can't be empty")
	IncorrectPrice     = errors.New("Price isn't correct")
	IncorrectFilter    = errors.New("Filter should has orders or menu")
	IncorrectMonth     = errors.New("month is required when period is 'day'")
	IncorrectValue     = errors.New("Incorrect value for period")
	IncorrectYear      = errors.New("year is required when period is 'month'")
	IncorrectPage      = errors.New("page must be 1 or greater")
	IncorrectPageSize  = errors.New("pageSize must be 1 or greater")
)

func CheckErrors(e error) int {
	if e == IncorrectPageSize || e == IncorrectPage || e == IncorrectYear || e == IncorrectMonth || e == DeleteOrder || e == IdOrder || e == ItemNameExists || e == ItemIdExists || e == ErrorFormatJson || e == ChangeID || e == PriceLessZero || e == QuantityLessZero || e == EmptyQ || e == IncorrectFilter || e == IncorrectPrice {
		return 400
	}
	if e == ServerError || e == DbError {
		return 500
	}
	if e == NotFoundID || e == EmptyFile || e == EmptyFileInventory {
		return 404
	}
	return 500
}
