package handlers

import (
	"net/http"
	"test-tt/models"
	"test-tt/services"

	"github.com/gin-gonic/gin"
)

var eventService = services.NewEventService()

func GetEvents(c *gin.Context) {
	ctx := c.Request.Context()
	events, err := eventService.GetAllEvents(ctx)
	if err != nil {

	}

	c.JSON(http.StatusOK, events)
}

func GetEventById(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	//

	event, err := eventService.GetEventById(ctx, id)
	if err != nil {

	}

	c.JSON(http.StatusOK, event)
}

func CreateEvent(c *gin.Context) {
	ctx := c.Request.Context()
	var event models.Event
	if err := c.ShouldBindBodyWithJSON(&event); err != nil {
		//
		return
	}

	if err := eventService.CreateEvent(ctx, &event); err != nil {

	}

	c.JSON(http.StatusCreated, event)
}