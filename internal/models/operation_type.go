package models

// OperationType represents the type of transaction operation
type OperationType struct {
	OperationTypeID uint   `gorm:"primaryKey;column:operation_type_id" json:"operation_type_id"`
	Description     string `gorm:"not null;column:description" json:"description"`
}

// TableName overrides the table name
func (OperationType) TableName() string {
	return "operation_types"
}

const (
	NormalPurchase           = 1
	PurchaseWithInstallments = 2
	Withdrawal               = 3
	CreditVoucher            = 4
)

func IsNegativeOperation(operationTypeID uint) bool {
	return operationTypeID == NormalPurchase ||
		operationTypeID == PurchaseWithInstallments ||
		operationTypeID == Withdrawal
}

func GetDefaultOperationTypes() []OperationType {
	return []OperationType{
		{OperationTypeID: NormalPurchase, Description: "Normal Purchase"},
		{OperationTypeID: PurchaseWithInstallments, Description: "Purchase with installments"},
		{OperationTypeID: Withdrawal, Description: "Withdrawal"},
		{OperationTypeID: CreditVoucher, Description: "Credit Voucher"},
	}
}
