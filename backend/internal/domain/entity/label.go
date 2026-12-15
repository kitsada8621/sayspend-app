package entity

// MaxLabelNameLength comes from the API contract.
const MaxLabelNameLength = 50

// Label is a Category or a Payment Method: a name a User gives to group Expenses.
type Label struct {
	ID   string
	Name string
}
