package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"webhook-dispatcher/internal/service"
)

type EventHandler struct {
	dispatcher *service.Dispatcher
}

func NewEventHandler(dispatcher *service.Dispatcher) *EventHandler {
	return &EventHandler{dispatcher: dispatcher}
}

type createEventRequest struct {
	EventType string          `json:"event_type" binding:"required"`
	Payload   json.RawMessage `json:"payload" binding:"required"`
}

type createEventResponse struct {
	EventID      string `json:"event_id"`
	DispatchedTo int    `json:"dispatched_to"`
}

// Create godoc
// @Summary      Publish an event
// @Description  Fans the event out to every subscription registered for its event_type
// @Tags         events
// @Accept       json
// @Produce      json
// @Param        event  body      createEventRequest  true  "Event"
// @Success      202    {object}  createEventResponse
// @Failure      400    {object}  errorResponse
// @Router       /events [post]
func (h *EventHandler) Create(c *gin.Context) {
	var req createEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	result, err := h.dispatcher.DispatchEvent(c.Request.Context(), req.EventType, req.Payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "failed to dispatch event"})
		return
	}

	c.JSON(http.StatusAccepted, createEventResponse{
		EventID:      result.EventID,
		DispatchedTo: result.DispatchedTo,
	})
}
