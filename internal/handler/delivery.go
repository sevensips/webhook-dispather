package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"webhook-dispatcher/internal/service"
)

type DeliveryHandler struct {
	dispatcher *service.Dispatcher
}

func NewDeliveryHandler(dispatcher *service.Dispatcher) *DeliveryHandler {
	return &DeliveryHandler{dispatcher: dispatcher}
}

// Get godoc
// @Summary      Delivery history for an event
// @Tags         deliveries
// @Produce      json
// @Param        event_id  path  string  true  "Event ID"
// @Success      200  {array}   model.Delivery
// @Failure      404  {object}  errorResponse
// @Router       /deliveries/{event_id} [get]
func (h *DeliveryHandler) Get(c *gin.Context) {
	eventID := c.Param("event_id")

	deliveries, err := h.dispatcher.GetDeliveries(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "failed to load deliveries"})
		return
	}
	if len(deliveries) == 0 {
		c.JSON(http.StatusNotFound, errorResponse{Error: "event not found"})
		return
	}

	c.JSON(http.StatusOK, deliveries)
}
