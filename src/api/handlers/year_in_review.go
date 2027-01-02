package handlers

import (
	"net/http"

	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// YearInReviewHandler serves the owner's recap of the last completed year.
type YearInReviewHandler struct {
	svc *services.YearInReviewService
}

func NewYearInReviewHandler(svc *services.YearInReviewService) *YearInReviewHandler {
	return &YearInReviewHandler{svc: svc}
}

// Get returns the recap of the last completed calendar year.
//
//	@Summary		Get the year in review
//	@Description	Recaps the last completed calendar year of the authenticated user's collection: coins added and sold, month-by-month activity, top rulers, mints, categories, materials and eras, auction outcomes, and one money summary (spend, value change, return). Coins without a purchase date are left out and counted in undatedCoinCount.
//	@Tags			Stats
//	@Produce		json
//	@Success		200	{object}	services.YearInReview
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/stats/year-in-review [get]
func (h *YearInReviewHandler) Get(c *gin.Context) {
	review, err := h.svc.GetYearInReview(c.GetUint("userId"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to build year in review", err)
		return
	}
	c.JSON(http.StatusOK, review)
}
