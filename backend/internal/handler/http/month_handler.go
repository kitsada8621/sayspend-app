package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
)

// monthHandler serves the totals of Months.
type monthHandler struct {
	months *month.Service
}

func (h monthHandler) summary(c fiber.Ctx) error {
	wanted, err := request.MonthParam(c)
	if err != nil {
		return err
	}
	summary, err := h.months.Summary(c.Context(), identity(c).UserID, wanted)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewMonthSummary(wanted, summary))
}

func (h monthHandler) dashboard(c fiber.Ctx) error {
	wanted, err := request.MonthQuery(c)
	if err != nil {
		return err
	}
	dashboard, err := h.months.Dashboard(c.Context(), identity(c).UserID, wanted)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewDashboard(dashboard))
}
