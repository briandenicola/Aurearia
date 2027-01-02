package services

import (
	"sort"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/repository"
)

// yearInReviewTopLimit bounds each "top" list in the recap.
const yearInReviewTopLimit = 5

// YearInReviewService builds the recap of the most recently completed
// calendar year. Only coins with a purchase date inside the year count as
// acquisitions; undated coins are reported as a count and never guessed.
type YearInReviewService struct {
	repo        *repository.YearInReviewRepository
	timeMachine *TimeMachineService
	clock       func() time.Time
}

func NewYearInReviewService(repo *repository.YearInReviewRepository, timeMachine *TimeMachineService) *YearInReviewService {
	return &YearInReviewService{repo: repo, timeMachine: timeMachine, clock: time.Now}
}

// WithClock overrides the time source. Tests use it to pin "today".
func (s *YearInReviewService) WithClock(clock func() time.Time) *YearInReviewService {
	s.clock = clock
	return s
}

// YearCoinRef names one coin the recap highlights.
type YearCoinRef struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	// Date is the purchase date (YYYY-MM-DD) for acquisitions.
	Date string `json:"date"`
}

// YearCountEntry is one label in a count-only breakdown. It carries no money
// so every non-financial slide can render from counts alone.
type YearCountEntry struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// YearInReviewMoney holds every amount in the recap. The story shows it on a
// single slide; nothing else in the response carries money.
type YearInReviewMoney struct {
	// Spent is the summed purchase price of the year's acquisitions.
	Spent float64 `json:"spent"`
	// PricedAcquisitions is how many acquisitions had a purchase price.
	PricedAcquisitions int     `json:"pricedAcquisitions"`
	AveragePrice       float64 `json:"averagePrice"`
	// BiggestPurchase is the highest-priced acquisition, nil when none has a price.
	BiggestPurchase      *YearCoinRef `json:"biggestPurchase"`
	BiggestPurchasePrice float64      `json:"biggestPurchasePrice"`
	// ValueStart and ValueEnd are the dated collection's value on the last
	// day of the previous year and of this year.
	ValueStart float64 `json:"valueStart"`
	ValueEnd   float64 `json:"valueEnd"`
	// InvestedEnd is the cost basis of the coins held at year end.
	InvestedEnd float64 `json:"investedEnd"`
	// UnrealizedGain is ValueEnd minus InvestedEnd.
	UnrealizedGain float64 `json:"unrealizedGain"`
	// ReturnPercent is UnrealizedGain as a percentage of InvestedEnd; nil when
	// nothing held at year end has a cost basis.
	ReturnPercent *float64 `json:"returnPercent"`
	SoldProceeds  float64  `json:"soldProceeds"`
	// RealizedGain sums sale price minus purchase price over sales that
	// recorded both; RealizedGainSales counts them.
	RealizedGain      float64 `json:"realizedGain"`
	RealizedGainSales int     `json:"realizedGainSales"`
	// ValuesFromPurchasePrice counts year-end holdings valued at their purchase
	// price because no valuation was on record, so the UI can say so.
	ValuesFromPurchasePrice int `json:"valuesFromPurchasePrice"`
}

// YearInReview is the recap of one calendar year.
type YearInReview struct {
	Year int `json:"year"`
	// HasData is false when the year has no dated acquisitions or sales.
	HasData    bool `json:"hasData"`
	CoinsAdded int  `json:"coinsAdded"`
	CoinsSold  int  `json:"coinsSold"`
	// CollectionStart and CollectionEnd count dated coins owned on the last
	// day of the previous year and of this year.
	CollectionStart int `json:"collectionStart"`
	CollectionEnd   int `json:"collectionEnd"`
	// ByMonth holds twelve acquisition counts, January first.
	ByMonth []int `json:"byMonth"`
	// BusiestMonth is 1-12, or 0 when nothing was added.
	BusiestMonth      int              `json:"busiestMonth"`
	FirstAcquisition  *YearCoinRef     `json:"firstAcquisition"`
	LatestAcquisition *YearCoinRef     `json:"latestAcquisition"`
	TopRulers         []YearCountEntry `json:"topRulers"`
	TopMints          []YearCountEntry `json:"topMints"`
	ByCategory        []YearCountEntry `json:"byCategory"`
	ByMaterial        []YearCountEntry `json:"byMaterial"`
	ByEra             []YearCountEntry `json:"byEra"`
	DistinctRulers    int              `json:"distinctRulers"`
	AuctionsWon       int              `json:"auctionsWon"`
	AuctionsLost      int              `json:"auctionsLost"`
	// UndatedCoinCount is how many owned coins have no purchase date and so
	// are left out of every figure above.
	UndatedCoinCount int               `json:"undatedCoinCount"`
	Money            YearInReviewMoney `json:"money"`
}

// RecapYear is the year the recap covers: the last completed calendar year.
func (s *YearInReviewService) RecapYear() int {
	return s.clock().UTC().Year() - 1
}

// GetYearInReview builds the recap of the last completed calendar year.
func (s *YearInReviewService) GetYearInReview(userID uint) (*YearInReview, error) {
	year := s.RecapYear()
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)

	acquired, err := s.repo.AcquiredBetween(userID, start, end)
	if err != nil {
		return nil, err
	}
	sold, err := s.repo.SoldBetween(userID, start, end)
	if err != nil {
		return nil, err
	}
	auctions, err := s.repo.AuctionOutcomesBetween(userID, start, end)
	if err != nil {
		return nil, err
	}
	before, err := s.timeMachine.GetSnapshot(userID, start.AddDate(0, 0, -1))
	if err != nil {
		return nil, err
	}
	after, err := s.timeMachine.GetSnapshot(userID, end.AddDate(0, 0, -1))
	if err != nil {
		return nil, err
	}

	review := &YearInReview{
		Year:             year,
		HasData:          len(acquired) > 0 || len(sold) > 0,
		CoinsAdded:       len(acquired),
		CoinsSold:        len(sold),
		CollectionStart:  before.CoinCount,
		CollectionEnd:    after.CoinCount,
		ByMonth:          make([]int, 12),
		AuctionsWon:      int(auctions.Won),
		AuctionsLost:     int(auctions.Lost),
		UndatedCoinCount: after.UndatedCoinCount,
	}

	rulers := map[string]int{}
	mints := map[string]int{}
	categories := map[string]int{}
	materials := map[string]int{}
	eras := map[string]int{}
	money := &review.Money

	for _, coin := range acquired {
		review.ByMonth[coin.PurchaseDate.UTC().Month()-1]++
		countLabel(rulers, coin.Ruler, false)
		countLabel(mints, coin.Mint, false)
		countLabel(categories, coin.Category, true)
		countLabel(materials, coin.Material, true)
		countLabel(eras, coin.Era, true)
		if coin.PurchasePrice != nil {
			money.Spent += *coin.PurchasePrice
			money.PricedAcquisitions++
			if money.BiggestPurchase == nil || *coin.PurchasePrice > money.BiggestPurchasePrice {
				ref := yearCoinRef(coin)
				money.BiggestPurchase = &ref
				money.BiggestPurchasePrice = *coin.PurchasePrice
			}
		}
	}
	if len(acquired) > 0 {
		first, latest := yearCoinRef(acquired[0]), yearCoinRef(acquired[len(acquired)-1])
		review.FirstAcquisition, review.LatestAcquisition = &first, &latest
		for month, count := range review.ByMonth {
			if count > 0 && (review.BusiestMonth == 0 || count > review.ByMonth[review.BusiestMonth-1]) {
				review.BusiestMonth = month + 1
			}
		}
	}
	if money.PricedAcquisitions > 0 {
		money.AveragePrice = money.Spent / float64(money.PricedAcquisitions)
	}

	review.DistinctRulers = len(rulers)
	review.TopRulers = topCounts(rulers, yearInReviewTopLimit)
	review.TopMints = topCounts(mints, yearInReviewTopLimit)
	review.ByCategory = topCounts(categories, 0)
	review.ByMaterial = topCounts(materials, 0)
	review.ByEra = topCounts(eras, 0)

	for _, coin := range sold {
		if coin.SoldPrice == nil {
			continue
		}
		money.SoldProceeds += *coin.SoldPrice
		if coin.PurchasePrice != nil {
			money.RealizedGain += *coin.SoldPrice - *coin.PurchasePrice
			money.RealizedGainSales++
		}
	}

	money.ValueStart = before.TotalValue
	money.ValueEnd = after.TotalValue
	money.InvestedEnd = after.TotalInvested
	money.UnrealizedGain = after.UnrealizedGain
	money.ValuesFromPurchasePrice = after.ValueBasis.FromPurchasePrice
	if after.TotalInvested > 0 {
		percent := after.UnrealizedGain / after.TotalInvested * 100
		money.ReturnPercent = &percent
	}

	return review, nil
}

func yearCoinRef(coin repository.YearCoin) YearCoinRef {
	ref := YearCoinRef{ID: coin.ID, Name: coin.Name}
	if coin.PurchaseDate != nil {
		ref.Date = coin.PurchaseDate.UTC().Format(dateLayout)
	}
	return ref
}

// countLabel tallies a label. Blank rulers and mints are skipped, since
// "Unspecified" is not a ruler; blank categories, materials and eras count as
// "Unspecified" so each breakdown still sums to the coins added.
func countLabel(into map[string]int, label string, keepBlank bool) {
	label = strings.TrimSpace(label)
	if label == "" {
		if !keepBlank {
			return
		}
		label = "Unspecified"
	}
	into[label]++
}

// topCounts orders by count descending then label; limit 0 keeps every entry.
func topCounts(from map[string]int, limit int) []YearCountEntry {
	out := make([]YearCountEntry, 0, len(from))
	for label, count := range from {
		out = append(out, YearCountEntry{Label: label, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
