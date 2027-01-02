package services

import (
	"math"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupYearInReview(t *testing.T, today time.Time) (*YearInReviewService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Coin{}, &models.CoinValueHistory{}, &models.CollectionHealthSnapshot{}, &models.AuctionLot{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	clock := func() time.Time { return today }
	timeMachine := NewTimeMachineService(repository.NewTimeMachineRepository(db)).WithClock(clock)
	svc := NewYearInReviewService(repository.NewYearInReviewRepository(db), timeMachine).WithClock(clock)
	return svc, db
}

func datePtr(y int, m time.Month, d int) *time.Time {
	value := day(y, m, d)
	return &value
}

func TestYearInReview_CoversLastCompletedYearOnly(t *testing.T) {
	svc, db := setupYearInReview(t, day(2027, time.January, 2))

	coins := []models.Coin{
		{Name: "Held from 2025", UserID: 1, Ruler: "Trajan", PurchasePrice: money(100), PurchaseDate: datePtr(2025, time.June, 1)},
		{Name: "Bought New Year's Day", UserID: 1, Ruler: "Hadrian", Mint: "Rome", Category: models.CategoryRoman, Material: models.MaterialSilver, PurchasePrice: money(50), PurchaseDate: datePtr(2026, time.January, 1)},
		{Name: "Bought in March", UserID: 1, Ruler: "Hadrian", Mint: "Rome", Category: models.CategoryRoman, Material: models.MaterialSilver, PurchasePrice: money(300), PurchaseDate: datePtr(2026, time.March, 14)},
		{Name: "Bought in March too", UserID: 1, Ruler: "Augustus", Category: models.CategoryRoman, Material: models.MaterialGold, PurchaseDate: datePtr(2026, time.March, 20)},
		{Name: "Bought New Year's Eve", UserID: 1, Category: models.CategoryGreek, Material: models.MaterialBronze, PurchasePrice: money(40), PurchaseDate: datePtr(2026, time.December, 31)},
		{Name: "Bought in 2027", UserID: 1, PurchasePrice: money(900), PurchaseDate: datePtr(2027, time.January, 1)},
		{Name: "No purchase date", UserID: 1, PurchasePrice: money(700)},
		{Name: "Wishlist", UserID: 1, IsWishlist: true, PurchasePrice: money(800), PurchaseDate: datePtr(2026, time.May, 1)},
		{Name: "Another user", UserID: 2, PurchasePrice: money(999), PurchaseDate: datePtr(2026, time.May, 1)},
	}
	if err := db.Create(&coins).Error; err != nil {
		t.Fatalf("create coins: %v", err)
	}

	review, err := svc.GetYearInReview(1)
	if err != nil {
		t.Fatalf("GetYearInReview: %v", err)
	}

	if review.Year != 2026 || !review.HasData {
		t.Fatalf("year=%d hasData=%v, want 2026 true", review.Year, review.HasData)
	}
	if review.CoinsAdded != 4 {
		t.Fatalf("coinsAdded = %d, want 4 (both year edges in, 2027, undated, wishlist and other users out)", review.CoinsAdded)
	}
	if review.UndatedCoinCount != 1 {
		t.Fatalf("undatedCoinCount = %d, want 1", review.UndatedCoinCount)
	}
	if review.CollectionStart != 1 || review.CollectionEnd != 5 {
		t.Fatalf("collection start/end = %d/%d, want 1/5", review.CollectionStart, review.CollectionEnd)
	}
	if review.ByMonth[0] != 1 || review.ByMonth[2] != 2 || review.ByMonth[11] != 1 || review.BusiestMonth != 3 {
		t.Fatalf("byMonth = %v busiest=%d, want Jan 1, Mar 2, Dec 1, busiest 3", review.ByMonth, review.BusiestMonth)
	}
	if review.FirstAcquisition == nil || review.FirstAcquisition.Name != "Bought New Year's Day" || review.FirstAcquisition.Date != "2026-01-01" {
		t.Fatalf("firstAcquisition = %+v", review.FirstAcquisition)
	}
	if review.LatestAcquisition == nil || review.LatestAcquisition.Name != "Bought New Year's Eve" {
		t.Fatalf("latestAcquisition = %+v", review.LatestAcquisition)
	}
	if len(review.TopRulers) != 2 || review.TopRulers[0] != (YearCountEntry{Label: "Hadrian", Count: 2}) {
		t.Fatalf("topRulers = %+v, want Hadrian first and blank rulers skipped", review.TopRulers)
	}
	if review.DistinctRulers != 2 || len(review.TopMints) != 1 {
		t.Fatalf("distinctRulers=%d topMints=%+v", review.DistinctRulers, review.TopMints)
	}
	if review.ByCategory[0] != (YearCountEntry{Label: string(models.CategoryRoman), Count: 3}) {
		t.Fatalf("byCategory = %+v", review.ByCategory)
	}

	m := review.Money
	if m.Spent != 390 || m.PricedAcquisitions != 3 || m.AveragePrice != 130 {
		t.Fatalf("spent=%v priced=%d avg=%v, want 390 3 130", m.Spent, m.PricedAcquisitions, m.AveragePrice)
	}
	if m.BiggestPurchase == nil || m.BiggestPurchase.Name != "Bought in March" || m.BiggestPurchasePrice != 300 {
		t.Fatalf("biggestPurchase = %+v %v", m.BiggestPurchase, m.BiggestPurchasePrice)
	}
	if m.ValueStart != 100 || m.ValueEnd != 490 || m.InvestedEnd != 490 || m.UnrealizedGain != 0 {
		t.Fatalf("value start/end=%v/%v invested=%v gain=%v", m.ValueStart, m.ValueEnd, m.InvestedEnd, m.UnrealizedGain)
	}
	if m.ReturnPercent == nil || *m.ReturnPercent != 0 {
		t.Fatalf("returnPercent = %v, want 0", m.ReturnPercent)
	}
}

func TestYearInReview_ValuationsSalesAndAuctions(t *testing.T) {
	svc, db := setupYearInReview(t, day(2027, time.March, 1))

	kept := models.Coin{Name: "Kept", UserID: 1, PurchasePrice: money(200), PurchaseDate: datePtr(2026, time.February, 1)}
	flipped := models.Coin{Name: "Flipped", UserID: 1, PurchasePrice: money(100), PurchaseDate: datePtr(2025, time.April, 1), IsSold: true, SoldPrice: money(160), SoldDate: datePtr(2026, time.August, 1)}
	gifted := models.Coin{Name: "Sold without cost", UserID: 1, IsSold: true, SoldPrice: money(40), PurchaseDate: datePtr(2024, time.April, 1), SoldDate: datePtr(2026, time.September, 1)}
	for _, coin := range []*models.Coin{&kept, &flipped, &gifted} {
		if err := db.Create(coin).Error; err != nil {
			t.Fatalf("create coin: %v", err)
		}
	}
	history := models.CoinValueHistory{CoinID: kept.ID, Value: 300, RecordedAt: day(2026, time.November, 1)}
	if err := db.Create(&history).Error; err != nil {
		t.Fatalf("create history: %v", err)
	}
	lots := []models.AuctionLot{
		{UserID: 1, Title: "Won in 2026", Status: models.AuctionStatusWon, AuctionEndTime: datePtr(2026, time.May, 1)},
		{UserID: 1, Title: "Won, sale date only", Status: models.AuctionStatusWon, SaleDate: datePtr(2026, time.June, 1)},
		{UserID: 1, Title: "Lost in 2026", Status: models.AuctionStatusLost, AuctionEndTime: datePtr(2026, time.July, 1)},
		{UserID: 1, Title: "Won in 2025", Status: models.AuctionStatusWon, AuctionEndTime: datePtr(2025, time.July, 1)},
		{UserID: 1, Title: "Still watching", Status: models.AuctionStatusWatching, AuctionEndTime: datePtr(2026, time.July, 1)},
	}
	if err := db.Create(&lots).Error; err != nil {
		t.Fatalf("create lots: %v", err)
	}

	review, err := svc.GetYearInReview(1)
	if err != nil {
		t.Fatalf("GetYearInReview: %v", err)
	}

	if review.CoinsAdded != 1 || review.CoinsSold != 2 {
		t.Fatalf("added=%d sold=%d, want 1 2", review.CoinsAdded, review.CoinsSold)
	}
	if review.AuctionsWon != 2 || review.AuctionsLost != 1 {
		t.Fatalf("auctions won=%d lost=%d, want 2 1", review.AuctionsWon, review.AuctionsLost)
	}
	m := review.Money
	if m.SoldProceeds != 200 || m.RealizedGain != 60 || m.RealizedGainSales != 1 {
		t.Fatalf("proceeds=%v realized=%v sales=%d, want 200 60 1", m.SoldProceeds, m.RealizedGain, m.RealizedGainSales)
	}
	if m.ValueEnd != 300 || m.InvestedEnd != 200 || m.UnrealizedGain != 100 || m.ValuesFromPurchasePrice != 0 {
		t.Fatalf("valueEnd=%v invested=%v gain=%v fallback=%d", m.ValueEnd, m.InvestedEnd, m.UnrealizedGain, m.ValuesFromPurchasePrice)
	}
	if m.ReturnPercent == nil || math.Abs(*m.ReturnPercent-50) > 1e-9 {
		t.Fatalf("returnPercent = %v, want 50", m.ReturnPercent)
	}
}

func TestYearInReview_EmptyYear(t *testing.T) {
	svc, db := setupYearInReview(t, day(2027, time.January, 2))
	undated := models.Coin{Name: "Undated", UserID: 1, PurchasePrice: money(10)}
	if err := db.Create(&undated).Error; err != nil {
		t.Fatalf("create coin: %v", err)
	}

	review, err := svc.GetYearInReview(1)
	if err != nil {
		t.Fatalf("GetYearInReview: %v", err)
	}
	if review.HasData || review.CoinsAdded != 0 || review.BusiestMonth != 0 || review.FirstAcquisition != nil {
		t.Fatalf("empty review = %+v", review)
	}
	if review.UndatedCoinCount != 1 || len(review.ByMonth) != 12 || review.TopRulers == nil {
		t.Fatalf("undated=%d byMonth=%v topRulers=%v", review.UndatedCoinCount, review.ByMonth, review.TopRulers)
	}
	if review.Money.ReturnPercent != nil || review.Money.BiggestPurchase != nil {
		t.Fatalf("money = %+v, want no return and no biggest purchase", review.Money)
	}
}
