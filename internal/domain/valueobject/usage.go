package valueobject

import "fmt"

// Usage represents the current token usage as a percentage
type Usage struct {
	percentage float64
}

// NewUsage creates a new Usage value object
func NewUsage(percentage float64) Usage {
	if percentage < 0 {
		percentage = 0
	}
	if percentage > 100 {
		percentage = 100
	}
	return Usage{percentage: percentage}
}

// NewUsageFromTokens calculates usage from used and limit values
func NewUsageFromTokens(used, limit int64) Usage {
	if limit <= 0 {
		return NewUsage(0)
	}
	percentage := (float64(used) / float64(limit)) * 100
	return NewUsage(percentage)
}

// Percentage returns the usage as a percentage (0-100)
func (u Usage) Percentage() float64 {
	return u.percentage
}

// Status returns the status level based on usage
func (u Usage) Status() string {
	switch {
	case u.percentage >= 90:
		return "critical"
	case u.percentage >= 70:
		return "warning"
	default:
		return "normal"
	}
}

// String returns a human-readable representation
func (u Usage) String() string {
	return fmt.Sprintf("%.1f%%", u.percentage)
}
