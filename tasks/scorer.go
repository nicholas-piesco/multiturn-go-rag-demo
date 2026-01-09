package tasks

import (
	"context"
	"fmt"

	"github.com/braintrustdata/multiturn-go-rag-demo/tools"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// Scorer evaluates tool execution quality
type Scorer struct{}

// NewScorer creates a new scorer
func NewScorer() *Scorer {
	return &Scorer{}
}

// ScoreTool scores a tool execution
func (s *Scorer) ScoreTool(ctx context.Context, toolName string, input, output map[string]any) *Score {
	tracer := otel.Tracer("cabify-whatsapp-bot")
	ctx, span := tracer.Start(ctx, fmt.Sprintf("score_%s", toolName))
	defer span.End()

	// Set span type as score
	_ = tools.SetJSONAttr(span, "braintrust.span_attributes", map[string]string{"type": "score"})

	// Simple rule-based scoring
	completeness := s.calculateCompleteness(output)
	validity := s.calculateValidity(toolName, input, output)
	overall := (completeness + validity) / 2.0

	score := &Score{
		Completeness: completeness,
		Validity:     validity,
		Overall:      overall,
		Rationale:    s.generateRationale(toolName, completeness, validity),
	}

	span.SetAttributes(
		attribute.Float64("score.completeness", completeness),
		attribute.Float64("score.validity", validity),
		attribute.Float64("score.overall", overall),
		attribute.String("score.rationale", score.Rationale),
	)

	return score
}

// calculateCompleteness checks if the output has expected fields
func (s *Scorer) calculateCompleteness(output map[string]any) float64 {
	if output == nil || len(output) == 0 {
		return 0.0
	}

	// Check for error field
	if _, hasError := output["error"]; hasError {
		return 0.3 // Partial score for error responses
	}

	// Simple heuristic: more fields = more complete
	fieldCount := len(output)
	if fieldCount >= 3 {
		return 1.0
	} else if fieldCount == 2 {
		return 0.7
	} else if fieldCount == 1 {
		return 0.5
	}

	return 0.0
}

// calculateValidity checks if the output is valid for the tool type
func (s *Scorer) calculateValidity(toolName string, input, output map[string]any) float64 {
	if output == nil {
		return 0.0
	}

	switch toolName {
	case "weather":
		// Check for expected weather fields
		if _, ok := output["temperature"]; ok {
			return 1.0
		}
		return 0.5

	case "calculator":
		// Check for expected calculation fields
		if _, ok := output["mean"]; ok {
			return 1.0
		}
		return 0.5

	case "knowledge_base":
		// Check for results
		if results, ok := output["results"]; ok {
			if resultsList, ok := results.([]map[string]any); ok && len(resultsList) > 0 {
				return 1.0
			}
		}
		return 0.5

	default:
		// Unknown tool, assume valid if has output
		return 0.7
	}
}

// generateRationale creates a human-readable explanation of the score
func (s *Scorer) generateRationale(toolName string, completeness, validity float64) string {
	if completeness >= 0.8 && validity >= 0.8 {
		return fmt.Sprintf("Tool '%s' executed successfully with complete and valid output", toolName)
	} else if completeness < 0.5 || validity < 0.5 {
		return fmt.Sprintf("Tool '%s' execution had incomplete or invalid output", toolName)
	}
	return fmt.Sprintf("Tool '%s' executed with partially complete output", toolName)
}
