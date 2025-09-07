package repositories

import (
	paymentRepository "payment-service/repositories/payment"
	paymetHistoryRepository "payment-service/repositories/paymenthistory"

	"gorm.io/gorm"
)

type Registry struct {
	db *gorm.DB
}

type IRepositoryRegistry interface {
	GetPayment() paymentRepository.IPaymentRepository
	GetPaymentHistory() paymetHistoryRepository.IPaymentHistoryRepository
	GetTx() *gorm.DB
}

func NewRepositoryRegistry(db *gorm.DB) IRepositoryRegistry {
	return &Registry{db: db}
}

func (r *Registry) GetPayment() paymentRepository.IPaymentRepository {
	return paymentRepository.NewPaymentRepository(r.db)
}

func (r *Registry) GetPaymentHistory() paymetHistoryRepository.IPaymentHistoryRepository {
	return paymetHistoryRepository.NewPaymentHistoryRepository(r.db)
}

func (r *Registry) GetTx() *gorm.DB {
	return r.db
}
