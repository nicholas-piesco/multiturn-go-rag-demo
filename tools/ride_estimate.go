package tools

import (
	"context"
	"fmt"
	"math"

	"go.opentelemetry.io/otel"
)

// RideEstimateTool provides ride pricing estimates
type RideEstimateTool struct{}

// NewRideEstimateTool creates a new ride estimate tool
func NewRideEstimateTool() *RideEstimateTool {
	return &RideEstimateTool{}
}

// Name returns the tool name
func (t *RideEstimateTool) Name() string {
	return "ride_estimate"
}

// Description returns the tool description
func (t *RideEstimateTool) Description() string {
	return "Get estimated fare and ETA for a Cabify ride. Input: {\"pickup\": \"location\", \"destination\": \"location\", \"ride_type\": \"standard|premium|xl\"}"
}

// Execute calculates ride estimate
func (t *RideEstimateTool) Execute(ctx context.Context, input map[string]any) (map[string]any, error) {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, "tool.ride_estimate")
	defer span.End()

	// Set span type as tool
	_ = SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "tool"})

	// Set input
	_ = SetJSONAttr(span, "braintrust.input_json", input)

	// Extract parameters
	pickup, _ := input["pickup"].(string)
	destination, _ := input["destination"].(string)
	rideType, ok := input["ride_type"].(string)
	if !ok {
		rideType = "standard"
	}

	if pickup == "" || destination == "" {
		return nil, fmt.Errorf("pickup and destination are required")
	}

	// Calculate estimate (mock data)
	estimate := t.calculateEstimate(pickup, destination, rideType)

	// Set output
	_ = SetJSONAttr(span, "braintrust.output_json", estimate)

	return estimate, nil
}

// calculateEstimate returns mock ride estimate data
func (t *RideEstimateTool) calculateEstimate(pickup, destination, rideType string) map[string]any {
	// Mock distance calculation (simple hash-based)
	distance := float64(5 + (len(pickup)+len(destination))%15) // 5-20 km
	duration := int(distance * 3)                              // ~3 min per km in traffic

	// Base rates by ride type
	baseRates := map[string]float64{
		"standard": 2.50,
		"premium":  4.50,
		"xl":       3.50,
	}
	perKmRates := map[string]float64{
		"standard": 0.80,
		"premium":  1.50,
		"xl":       1.10,
	}

	baseRate, ok := baseRates[rideType]
	if !ok {
		baseRate = baseRates["standard"]
		rideType = "standard"
	}
	perKmRate := perKmRates[rideType]

	// Calculate fare
	bookingFee := 1.50
	distanceFare := distance * perKmRate
	timeFare := float64(duration) * 0.15 // per minute
	totalFare := baseRate + distanceFare + timeFare + bookingFee

	// Round to 2 decimals
	totalFare = math.Round(totalFare*100) / 100

	return map[string]any{
		"pickup":       pickup,
		"destination":  destination,
		"ride_type":    rideType,
		"distance_km":  fmt.Sprintf("%.1f", distance),
		"duration_min": duration,
		"fare": map[string]any{
			"base":         fmt.Sprintf("%.2f", baseRate),
			"distance":     fmt.Sprintf("%.2f", distanceFare),
			"time":         fmt.Sprintf("%.2f", timeFare),
			"booking_fee":  fmt.Sprintf("%.2f", bookingFee),
			"total":        fmt.Sprintf("%.2f", totalFare),
			"currency":     "EUR",
		},
		"eta_minutes":  duration + 5, // Add 5 min for driver to arrive
		"surge_active": false,
	}
}
