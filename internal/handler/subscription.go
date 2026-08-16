package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"webhook-dispatcher/internal/repository"
	"webhook-dispatcher/internal/service"
)

type SubscriptionHandler struct {
	svc *service.SubscriptionService
}

func NewSubscriptionHandler(svc *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

type createSubscriptionRequest struct {
	EventType string `json:"event_type" binding:"required"`
	TargetURL string `json:"target_url" binding:"required"`
}

type subscriptionResponse struct {
	ID        int64  `json:"id"`
	EventType string `json:"event_type"`
	TargetURL string `json:"target_url"`
}

// Create godoc
// @Summary      Create a subscription
// @Description  Register a URL to receive a given event type
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      createSubscriptionRequest  true  "Subscription"
// @Success      201  {object}  subscriptionResponse
// @Failure      400  {object}  errorResponse
// @Router       /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req createSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	sub, err := h.svc.Create(c.Request.Context(), req.EventType, req.TargetURL)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEventType) || errors.Is(err, service.ErrInvalidTargetURL) {
			c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "failed to create subscription"})
		return
	}

	c.JSON(http.StatusCreated, subscriptionResponse{
		ID:        sub.ID,
		EventType: sub.EventType,
		TargetURL: sub.TargetURL,
	})
}

// List godoc
// @Summary      List subscriptions
// @Tags         subscriptions
// @Produce      json
// @Success      200  {array}  subscriptionResponse
// @Router       /subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
	subs, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "failed to list subscriptions"})
		return
	}

	resp := make([]subscriptionResponse, 0, len(subs))
	for _, s := range subs {
		resp = append(resp, subscriptionResponse{ID: s.ID, EventType: s.EventType, TargetURL: s.TargetURL})
	}
	c.JSON(http.StatusOK, resp)
}

// Delete godoc
// @Summary      Delete a subscription
// @Tags         subscriptions
// @Param        id   path  int  true  "Subscription ID"
// @Success      204
// @Failure      404  {object}  errorResponse
// @Failure      409  {object}  errorResponse
// @Router       /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse{Error: "subscription not found"})
			return
		}
		if isForeignKeyViolation(err) {
			c.JSON(http.StatusConflict, errorResponse{Error: "subscription has delivery history and cannot be deleted"})
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "failed to delete subscription"})
		return
	}

	c.Status(http.StatusNoContent)
}
