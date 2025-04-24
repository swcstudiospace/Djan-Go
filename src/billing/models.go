package billing

import (
	"time"

	"github.com/spectrumwebco/django-go/src/core/models"
	"gorm.io/gorm"
)

type Plan struct {
	models.Model
	Name        string  `json:"name" gorm:"unique;index;not null"`
	Description string  `json:"description"`
	Price       float64 `json:"price" gorm:"not null"`
	Interval    string  `json:"interval" gorm:"not null"` // monthly, yearly, etc.
	Features    string  `json:"features" gorm:"type:text"`
	IsActive    bool    `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Plan) TableName() string {
	return "billing_plan"
}

type Subscription struct {
	models.Model
	UserID             uint      `json:"user_id" gorm:"index;not null"`
	PlanID             uint      `json:"plan_id" gorm:"index;not null"`
	Status             string    `json:"status" gorm:"not null"` // active, canceled, past_due, etc.
	StartDate          time.Time `json:"start_date" gorm:"not null"`
	EndDate            time.Time `json:"end_date"`
	TrialEnd           time.Time `json:"trial_end"`
	CancelAtPeriodEnd  bool      `json:"cancel_at_period_end" gorm:"default:false"`
	CanceledAt         time.Time `json:"canceled_at"`
	CurrentPeriodStart time.Time `json:"current_period_start"`
	CurrentPeriodEnd   time.Time `json:"current_period_end"`
	CreatedAt          time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Subscription) TableName() string {
	return "billing_subscription"
}

type Invoice struct {
	models.Model
	UserID         uint      `json:"user_id" gorm:"index;not null"`
	SubscriptionID uint      `json:"subscription_id" gorm:"index"`
	Amount         float64   `json:"amount" gorm:"not null"`
	Currency       string    `json:"currency" gorm:"not null"`
	Status         string    `json:"status" gorm:"not null"` // paid, unpaid, void, etc.
	DueDate        time.Time `json:"due_date"`
	PaidAt         time.Time `json:"paid_at"`
	InvoiceNumber  string    `json:"invoice_number" gorm:"unique;index"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Invoice) TableName() string {
	return "billing_invoice"
}

type InvoiceItem struct {
	models.Model
	InvoiceID    uint      `json:"invoice_id" gorm:"index;not null"`
	Description  string    `json:"description" gorm:"not null"`
	Amount       float64   `json:"amount" gorm:"not null"`
	Currency     string    `json:"currency" gorm:"not null"`
	Quantity     int       `json:"quantity" gorm:"default:1"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (InvoiceItem) TableName() string {
	return "billing_invoiceitem"
}

type Payment struct {
	models.Model
	UserID        uint      `json:"user_id" gorm:"index;not null"`
	InvoiceID     uint      `json:"invoice_id" gorm:"index"`
	Amount        float64   `json:"amount" gorm:"not null"`
	Currency      string    `json:"currency" gorm:"not null"`
	PaymentMethod string    `json:"payment_method" gorm:"not null"`
	Status        string    `json:"status" gorm:"not null"` // succeeded, failed, pending, etc.
	TransactionID string    `json:"transaction_id" gorm:"unique;index"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Payment) TableName() string {
	return "billing_payment"
}

type UserCredits struct {
	models.Model
	UserID    uint      `json:"user_id" gorm:"index;not null;unique"`
	Balance   float64   `json:"balance" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (UserCredits) TableName() string {
	return "billing_usercredits"
}

type CreditTransaction struct {
	models.Model
	UserID          uint      `json:"user_id" gorm:"index;not null"`
	Amount          float64   `json:"amount" gorm:"not null"`
	Balance         float64   `json:"balance" gorm:"not null"`
	TransactionType string    `json:"transaction_type" gorm:"not null"` // credit, debit, refund, etc.
	Description     string    `json:"description"`
	ReferenceID     string    `json:"reference_id" gorm:"index"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (CreditTransaction) TableName() string {
	return "billing_credittransaction"
}

type Coupon struct {
	models.Model
	Code           string    `json:"code" gorm:"unique;index;not null"`
	Description    string    `json:"description"`
	DiscountType   string    `json:"discount_type" gorm:"not null"` // percentage, fixed_amount
	DiscountAmount float64   `json:"discount_amount" gorm:"not null"`
	Currency       string    `json:"currency"`
	MaxUses        int       `json:"max_uses"`
	UsesCount      int       `json:"uses_count" gorm:"default:0"`
	ValidFrom      time.Time `json:"valid_from"`
	ValidUntil     time.Time `json:"valid_until"`
	IsActive       bool      `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Coupon) TableName() string {
	return "billing_coupon"
}

type CouponRedemption struct {
	models.Model
	UserID        uint      `json:"user_id" gorm:"index;not null"`
	CouponID      uint      `json:"coupon_id" gorm:"index;not null"`
	SubscriptionID uint     `json:"subscription_id" gorm:"index"`
	RedeemedAt    time.Time `json:"redeemed_at" gorm:"autoCreateTime"`
}

func (CouponRedemption) TableName() string {
	return "billing_couponredemption"
}

type BillingManager struct {
	db *gorm.DB
}

func NewBillingManager(db *gorm.DB) *BillingManager {
	return &BillingManager{db: db}
}

func (m *BillingManager) CreatePlan(name, description string, price float64, interval string) (*Plan, error) {
	plan := &Plan{
		Name:        name,
		Description: description,
		Price:       price,
		Interval:    interval,
		IsActive:    true,
	}

	if err := m.db.Create(plan).Error; err != nil {
		return nil, err
	}

	return plan, nil
}

func (m *BillingManager) GetActivePlans() ([]Plan, error) {
	var plans []Plan
	if err := m.db.Where("is_active = ?", true).Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

func (m *BillingManager) CreateSubscription(userID, planID uint, startDate time.Time) (*Subscription, error) {
	var plan Plan
	if err := m.db.First(&plan, planID).Error; err != nil {
		return nil, err
	}

	var endDate time.Time
	switch plan.Interval {
	case "monthly":
		endDate = startDate.AddDate(0, 1, 0)
	case "yearly":
		endDate = startDate.AddDate(1, 0, 0)
	default:
		endDate = startDate.AddDate(0, 1, 0) // Default to monthly
	}

	subscription := &Subscription{
		UserID:             userID,
		PlanID:             planID,
		Status:             "active",
		StartDate:          startDate,
		EndDate:            endDate,
		CurrentPeriodStart: startDate,
		CurrentPeriodEnd:   endDate,
	}

	if err := m.db.Create(subscription).Error; err != nil {
		return nil, err
	}

	return subscription, nil
}

func (m *BillingManager) CancelSubscription(subscriptionID uint, cancelAtPeriodEnd bool) error {
	var subscription Subscription
	if err := m.db.First(&subscription, subscriptionID).Error; err != nil {
		return err
	}

	subscription.CancelAtPeriodEnd = cancelAtPeriodEnd
	subscription.CanceledAt = time.Now()

	if !cancelAtPeriodEnd {
		subscription.Status = "canceled"
	}

	return m.db.Save(&subscription).Error
}

func (m *BillingManager) CreateInvoice(userID, subscriptionID uint, amount float64, currency, description string) (*Invoice, error) {
	invoiceNumber := generateInvoiceNumber()

	invoice := &Invoice{
		UserID:         userID,
		SubscriptionID: subscriptionID,
		Amount:         amount,
		Currency:       currency,
		Status:         "unpaid",
		DueDate:        time.Now().AddDate(0, 0, 14), // Due in 14 days
		InvoiceNumber:  invoiceNumber,
		Description:    description,
	}

	if err := m.db.Create(invoice).Error; err != nil {
		return nil, err
	}

	return invoice, nil
}

func (m *BillingManager) AddInvoiceItem(invoiceID uint, description string, amount float64, currency string, quantity int) (*InvoiceItem, error) {
	item := &InvoiceItem{
		InvoiceID:   invoiceID,
		Description: description,
		Amount:      amount,
		Currency:    currency,
		Quantity:    quantity,
	}

	if err := m.db.Create(item).Error; err != nil {
		return nil, err
	}

	var invoice Invoice
	if err := m.db.First(&invoice, invoiceID).Error; err != nil {
		return nil, err
	}

	invoice.Amount += amount * float64(quantity)
	if err := m.db.Save(&invoice).Error; err != nil {
		return nil, err
	}

	return item, nil
}

func (m *BillingManager) RecordPayment(userID, invoiceID uint, amount float64, currency, paymentMethod, transactionID string) (*Payment, error) {
	payment := &Payment{
		UserID:        userID,
		InvoiceID:     invoiceID,
		Amount:        amount,
		Currency:      currency,
		PaymentMethod: paymentMethod,
		Status:        "succeeded",
		TransactionID: transactionID,
	}

	if err := m.db.Create(payment).Error; err != nil {
		return nil, err
	}

	var invoice Invoice
	if err := m.db.First(&invoice, invoiceID).Error; err != nil {
		return nil, err
	}

	invoice.Status = "paid"
	invoice.PaidAt = time.Now()
	if err := m.db.Save(&invoice).Error; err != nil {
		return nil, err
	}

	return payment, nil
}

func (m *BillingManager) AddCredits(userID uint, amount float64, transactionType, description, referenceID string) error {
	var credits UserCredits
	result := m.db.Where("user_id = ?", userID).First(&credits)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			credits = UserCredits{
				UserID:  userID,
				Balance: 0,
			}
			if err := m.db.Create(&credits).Error; err != nil {
				return err
			}
		} else {
			return result.Error
		}
	}

	newBalance := credits.Balance + amount
	if err := m.db.Model(&credits).Update("balance", newBalance).Error; err != nil {
		return err
	}

	transaction := CreditTransaction{
		UserID:          userID,
		Amount:          amount,
		Balance:         newBalance,
		TransactionType: transactionType,
		Description:     description,
		ReferenceID:     referenceID,
	}

	return m.db.Create(&transaction).Error
}

func (m *BillingManager) DeductCredits(userID uint, amount float64, transactionType, description, referenceID string) error {
	var credits UserCredits
	if err := m.db.Where("user_id = ?", userID).First(&credits).Error; err != nil {
		return err
	}

	if credits.Balance < amount {
		return ErrInsufficientCredits
	}

	newBalance := credits.Balance - amount
	if err := m.db.Model(&credits).Update("balance", newBalance).Error; err != nil {
		return err
	}

	transaction := CreditTransaction{
		UserID:          userID,
		Amount:          -amount,
		Balance:         newBalance,
		TransactionType: transactionType,
		Description:     description,
		ReferenceID:     referenceID,
	}

	return m.db.Create(&transaction).Error
}

func (m *BillingManager) GetUserCredits(userID uint) (*UserCredits, error) {
	var credits UserCredits
	if err := m.db.Where("user_id = ?", userID).First(&credits).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			credits = UserCredits{
				UserID:  userID,
				Balance: 0,
			}
			if err := m.db.Create(&credits).Error; err != nil {
				return nil, err
			}
			return &credits, nil
		}
		return nil, err
	}
	return &credits, nil
}

func (m *BillingManager) GetUserCreditTransactions(userID uint, limit, offset int) ([]CreditTransaction, error) {
	var transactions []CreditTransaction
	if err := m.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

func (m *BillingManager) CreateCoupon(code, description, discountType string, discountAmount float64, currency string, maxUses int, validFrom, validUntil time.Time) (*Coupon, error) {
	coupon := &Coupon{
		Code:           code,
		Description:    description,
		DiscountType:   discountType,
		DiscountAmount: discountAmount,
		Currency:       currency,
		MaxUses:        maxUses,
		ValidFrom:      validFrom,
		ValidUntil:     validUntil,
		IsActive:       true,
	}

	if err := m.db.Create(coupon).Error; err != nil {
		return nil, err
	}

	return coupon, nil
}

func (m *BillingManager) RedeemCoupon(userID uint, couponCode string, subscriptionID uint) error {
	var coupon Coupon
	if err := m.db.Where("code = ? AND is_active = ?", couponCode, true).First(&coupon).Error; err != nil {
		return err
	}

	now := time.Now()
	if !coupon.ValidFrom.IsZero() && now.Before(coupon.ValidFrom) {
		return ErrCouponNotYetValid
	}

	if !coupon.ValidUntil.IsZero() && now.After(coupon.ValidUntil) {
		return ErrCouponExpired
	}

	if coupon.MaxUses > 0 {
		var count int64
		if err := m.db.Model(&CouponRedemption{}).Where("coupon_id = ?", coupon.ID).Count(&count).Error; err != nil {
			return err
		}

		if int(count) >= coupon.MaxUses {
			return ErrCouponMaxUsesReached
		}
	}

	var count int64
	if err := m.db.Model(&CouponRedemption{}).Where("user_id = ? AND coupon_id = ?", userID, coupon.ID).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return ErrCouponAlreadyRedeemed
	}

	redemption := CouponRedemption{
		UserID:        userID,
		CouponID:      coupon.ID,
		SubscriptionID: subscriptionID,
	}

	if err := m.db.Create(&redemption).Error; err != nil {
		return err
	}

	if err := m.db.Model(&coupon).Update("uses_count", coupon.UsesCount+1).Error; err != nil {
		return err
	}

	return nil
}

var (
	ErrInsufficientCredits   = errors.New("insufficient credits")
	ErrCouponNotYetValid     = errors.New("coupon not yet valid")
	ErrCouponExpired         = errors.New("coupon expired")
	ErrCouponMaxUsesReached  = errors.New("coupon max uses reached")
	ErrCouponAlreadyRedeemed = errors.New("coupon already redeemed")
)


func generateInvoiceNumber() string {
	return fmt.Sprintf("INV-%s-%06d", time.Now().Format("20060102"), rand.Intn(1000000))
}
