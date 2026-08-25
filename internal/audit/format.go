package audit

import (
	"encoding/json"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"strings"
)

func SafeDetails(values map[string]string) string {
	clean := map[string]string{}
	for k, v := range values {
		if strings.Contains(strings.ToLower(k), "password") || strings.Contains(strings.ToLower(k), "token") {
			continue
		}
		clean[k] = v
	}
	b, _ := json.Marshal(clean)
	return string(b)
}
func EventSummary(e domain.AuditEvent) string {
	return fmt.Sprintf("%s %s/%s %s=%s", e.Action, e.ObjectType, e.ObjectID, e.Result, e.RequestID)
}
func ValidResult(result string) bool {
	switch result {
	case "ok", "rejected", "failed", "pending":
		return true
	default:
		return false
	}
}
