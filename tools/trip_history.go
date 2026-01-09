package tools

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
)

// TripHistoryTool provides access to past trips
type TripHistoryTool struct{}

// NewTripHistoryTool creates a new trip history tool
func NewTripHistoryTool() *TripHistoryTool {
	return &TripHistoryTool{}
}

// Name returns the tool name
func (t *TripHistoryTool) Name() string {
	return "trip_history"
}

// Description returns the tool description
func (t *TripHistoryTool) Description() string {
	return "Look up past Cabify trips for a user. Input: {\"user_phone\": \"phone number\", \"limit\": 5}"
}

// Execute retrieves trip history
func (t *TripHistoryTool) Execute(ctx context.Context, input map[string]any) (map[string]any, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "tool.trip_history")
	defer span.End()

	// Set span type as tool
	_ = SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "tool"})

	// Set input
	_ = SetJSONAttr(span, "braintrust.input_json", input)

	// Extract parameters
	userPhone, _ := input["user_phone"].(string)
	limit := 5
	if l, ok := input["limit"].(float64); ok {
		limit = int(l)
	} else if l, ok := input["limit"].(int); ok {
		limit = l
	}

	if userPhone == "" {
		return nil, fmt.Errorf("user_phone parameter is required")
	}

	if limit < 1 {
		limit = 5
	}
	if limit > 10 {
		limit = 10
	}

	// Get mock trip history
	trips := t.getMockTripHistory(userPhone, limit)

	result := map[string]any{
		"user_phone": userPhone,
		"trips":      trips,
		"count":      len(trips),
	}

	// Set output
	_ = SetJSONAttr(span, "braintrust.output_json", result)

	return result, nil
}

// getMockTripHistory returns mock trip data
func (t *TripHistoryTool) getMockTripHistory(userPhone string, limit int) []map[string]any {
	now := time.Now()
	trips := []map[string]any{}

	// Generate mock trips
	for i := 0; i < limit; i++ {
		tripDate := now.AddDate(0, 0, -(i+1)*3) // Every 3 days back
		trips = append(trips, map[string]any{
			"trip_id":     fmt.Sprintf("trip_%d", 1000+i),
			"date":        tripDate.Format("2006-01-02"),
			"time":        tripDate.Format("15:04"),
			"pickup":      t.getMockLocation(i, "pickup"),
			"destination": t.getMockLocation(i, "destination"),
			"fare":        fmt.Sprintf("%.2f EUR", 8.50+float64(i)*2.5),
			"ride_type":   t.getMockRideType(i),
			"status":      "completed",
		})
	}

	return trips
}

// getMockLocation returns mock locations
func (t *TripHistoryTool) getMockLocation(index int, locType string) string {
	pickups := []string{"Calle Mayor 15, Madrid", "Avenida Diagonal 300, Barcelona", "Gran Vía 20, Madrid", "Plaza Catalunya, Barcelona", "Calle Serrano 50, Madrid"}
	destinations := []string{"Aeropuerto Barajas", "Sagrada Familia", "Retiro Park", "Camp Nou", "Museo del Prado"}

	if locType == "pickup" {
		return pickups[index%len(pickups)]
	}
	return destinations[index%len(destinations)]
}

// getMockRideType returns mock ride types
func (t *TripHistoryTool) getMockRideType(index int) string {
	types := []string{"standard", "premium", "standard", "xl", "standard"}
	return types[index%len(types)]
}
