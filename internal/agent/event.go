package agent

var taskStatusMap = map[string]int{
	"StatusJobStop":    -1,
	"StatusJobPending": 1,
	"StatusJobRunning": 2,
	"StatusJobPaused":  3,
	"StatusJobSucceed": 4,
	"StatusJobFailed":  5,
}
