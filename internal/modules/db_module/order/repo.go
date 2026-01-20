package order

import (
	"trading-bot/internal/models"
	"trading-bot/internal/modules/utils"

	"gorm.io/gorm"
)

var (
	OrderRepoInstance    *OrderRepo
	NewOrderRepoInstance = func(db *gorm.DB) *OrderRepo {
		if OrderRepoInstance == nil {
			OrderRepoInstance = &OrderRepo{
				BaseRepo: models.BaseRepo{
					Db: db,
				},
			}
		}
		return OrderRepoInstance
	}
)

type IOrderRepo interface {
	CreateOrder(order *models.Order) error
	UpdateOrderStatus(order *models.Order) error
	CreatePosition(position *models.Position) error
	UpdatePosition(position *models.Position) error
	GetAllPositionsForTheDay() ([]*models.Position, error)
	GetAllPositionsForADate(date string) ([]*models.Position, error)
}

type OrderRepo struct {
	models.BaseRepo
}

func (o *OrderRepo) CreateOrder(order *models.Order) error {
	return o.Db.Create(order).Error
}

func (o *OrderRepo) UpdateOrderStatus(order *models.Order) error {
	return o.Db.Model(&models.Order{}).Where("id = ?", order.Id).Updates(order).Error
}

func (o *OrderRepo) CreatePosition(position *models.Position) error {
	return o.Db.Create(position).Error
}

func (o *OrderRepo) UpdatePosition(position *models.Position) error {
	return o.Db.Model(&models.Position{}).Where("id = ?", position.Id).Updates(position).Error
}

func (o *OrderRepo) GetAllPositionsForTheDay() ([]*models.Position, error) {
	positions := []*models.Position{}
	startTime, _ := utils.GetParticularLocalTime(9, 0)
	endTime, _ := utils.GetParticularLocalTime(16, 0)
	return positions, o.Db.Where("created_at >= ? AND created_at < ?", startTime.Unix(), endTime.Unix()).Find(&positions).Error
}

func (o *OrderRepo) GetAllPositionsForADate(date string) ([]*models.Position, error) {
	positions := []*models.Position{}
	startTime, _ := utils.GetLocalTimeFromDateAndTime(date, 9, 0) //utils.GetParticularLocalTime(9, 0)
	endTime, _ := utils.GetLocalTimeFromDateAndTime(date, 16, 0)  //utils.GetParticularLocalTime(16, 0)
	return positions, o.Db.Where("created_at >= ? AND created_at < ?", startTime.Unix(), endTime.Unix()).Find(&positions).Error
}
