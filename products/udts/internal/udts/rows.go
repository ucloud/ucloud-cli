package udts

import (
	"fmt"

	"github.com/ucloud/ucloud-cli/internal/common"
)

// commandName is the top-level command name for the UDTS product.
const commandName = "udts"

// resourceIDFlag is the resource-id flag name (--task-id).
const resourceIDFlag = "task-id"

// taskRow is the output struct for `udts list`. Field names match API doc
// ListDataItem; field declaration order = table column order.
type taskRow struct {
	TaskId        string
	Name          string
	Type          string
	ServiceType   string
	Status        string
	Progress      string
	CurRetryCount int
	MaxRetryCount int
	ChargeType    string
	CreateTime    string
	ExpireTime    string
	AutoRenew     string
	IsExpire      string
}

// formatProgress returns a human-readable progress string from Percentage.
func formatProgress(p float64) string {
	if p <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", p)
}

// formatTimestamp returns a human-readable time from a unix timestamp.
// Returns "-" for zero. Uses the platform's internal/common.FormatDateTime.
func formatTimestamp(ts int) string {
	if ts <= 0 {
		return "-"
	}
	return common.FormatDateTime(ts)
}

// historyRow is the output struct for `udts history`. Fields match API doc
// TaskHistoryItem.
type historyRow struct {
	CreateTimeH string
	AntState    string
	AntID       string
	CreateTime  int
}

// precheckResultRow is the output struct for `udts precheck-result`.
// Fields match API doc CheckResultItem.
type precheckResultRow struct {
	Type        string
	State       string
	ErrMessage  string
	Instruction string
	IsTarget    bool
}
