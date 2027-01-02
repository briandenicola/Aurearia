package repository

import (
	"time"

	"gorm.io/gorm"
)

// YearInReviewRepository reads the coins and auction lots that changed hands
// during a calendar year. The collection's state at each end of the year comes
// from TimeMachineRepository.
type YearInReviewRepository struct {
	db *gorm.DB
}

func NewYearInReviewRepository(db *gorm.DB) *YearInReviewRepository {
	return &YearInReviewRepository{db: db}
}

// YearCoin is one coin acquired or sold during the year.
type YearCoin struct {
	ID            uint
	Name          string
	Category      string
	Material      string
	Era           string
	Ruler         string
	Mint          string
	PurchasePrice *float64
	PurchaseDate  *time.Time
	SoldPrice     *float64
	SoldDate      *time.Time
}

// AuctionOutcomes counts the auction lots a user won and lost in the year.
type AuctionOutcomes struct {
	Won  int64
	Lost int64
}

const yearCoinColumns = "id, name, category, material, era, ruler, mint, purchase_price, purchase_date, sold_price, sold_date"

// AcquiredBetween returns non-wishlist coins with a purchase date in
// [start, end), oldest first. Coins with no purchase date are never returned:
// they cannot be placed in a year.
func (r *YearInReviewRepository) AcquiredBetween(userID uint, start, end time.Time) ([]YearCoin, error) {
	var coins []YearCoin
	err := r.db.Table("coins").Select(yearCoinColumns).
		Where("user_id = ? AND is_wishlist = ?", userID, false).
		Where("purchase_date >= ? AND purchase_date < ?", start, end).
		Order("purchase_date ASC, id ASC").
		Scan(&coins).Error
	return coins, err
}

// SoldBetween returns coins marked sold with a sold date in [start, end).
func (r *YearInReviewRepository) SoldBetween(userID uint, start, end time.Time) ([]YearCoin, error) {
	var coins []YearCoin
	err := r.db.Table("coins").Select(yearCoinColumns).
		Where("user_id = ? AND is_wishlist = ? AND is_sold = ?", userID, false, true).
		Where("sold_date >= ? AND sold_date < ?", start, end).
		Order("sold_date ASC, id ASC").
		Scan(&coins).Error
	return coins, err
}

// AuctionOutcomesBetween counts won and lost lots whose auction ended in
// [start, end), using the sale date when no end time was recorded.
func (r *YearInReviewRepository) AuctionOutcomesBetween(userID uint, start, end time.Time) (AuctionOutcomes, error) {
	var rows []struct {
		Status string
		Count  int64
	}
	err := r.db.Table("auction_lots").Select("status, COUNT(*) AS count").
		Where("user_id = ? AND status IN ?", userID, []string{"won", "lost"}).
		Where("COALESCE(auction_end_time, sale_date) >= ? AND COALESCE(auction_end_time, sale_date) < ?", start, end).
		Group("status").
		Scan(&rows).Error
	if err != nil {
		return AuctionOutcomes{}, err
	}
	var outcomes AuctionOutcomes
	for _, row := range rows {
		switch row.Status {
		case "won":
			outcomes.Won = row.Count
		case "lost":
			outcomes.Lost = row.Count
		}
	}
	return outcomes, nil
}
