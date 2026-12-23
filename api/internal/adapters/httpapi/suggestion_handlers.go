package httpapi

import (
	"github.com/gofiber/fiber/v3"
	"github.com/sakuplan/api/internal/application"
	"github.com/sakuplan/api/internal/domain"
)

type suggestionResponse struct {
	ID                string                   `json:"id"`
	Kind              domain.SuggestionKind    `json:"kind"`
	CategoryID        string                   `json:"category_id"`
	CategoryName      string                   `json:"category_name"`
	CurrentAmount     domain.Money             `json:"current_amount"`
	SuggestedAmount   domain.Money             `json:"suggested_amount"`
	ReasonCode        domain.SuggestionReason  `json:"reason_code"`
	Explanation       string                   `json:"explanation"`
	ExplanationSource domain.ExplanationSource `json:"explanation_source"`
}

func mapSuggestion(v application.ExplainedSuggestion) suggestionResponse {
	return suggestionResponse{ID: v.ID, Kind: v.Kind, CategoryID: v.CategoryID, CategoryName: v.CategoryName, CurrentAmount: v.CurrentAmount, SuggestedAmount: v.SuggestedAmount, ReasonCode: v.ReasonCode, Explanation: v.Explanation, ExplanationSource: v.Source}
}

func (s *Server) listSuggestions(c fiber.Ctx) error {
	items, err := s.svc.Suggestions.List(c, userID(c))
	if err != nil {
		return err
	}
	out := make([]suggestionResponse, 0, len(items))
	for _, item := range items {
		out = append(out, mapSuggestion(item))
	}
	return c.JSON(fiber.Map{"data": out})
}

func (s *Server) applySuggestion(c fiber.Ctx) error {
	budget, err := s.svc.Suggestions.Apply(c, userID(c), c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(mapBudget(budget))
}

func (s *Server) dismissSuggestion(c fiber.Ctx) error {
	if err := s.svc.Suggestions.Dismiss(c, userID(c), c.Params("id")); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
