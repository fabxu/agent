package constant

const (
	FlagConfig   = "config"
	CfgSQLDB     = "sqldb"
	CfgRedis     = "redis"
	CfgRedisType = "single"
	CfgRedisDB   = 0
	CfgCluster   = "cluster"
	CfgInstance  = "HOSTNAME"

	CfgAws   = "aws"
	EmptyStr = ""

	RedisStreamCancelGroup = "kaiwu-cancel-t2v-%d"
	RedisStreamTaskGroup   = "kaiwu-task-t2v"

	StreamTask   = "kaiwu:task:t2v"
	StreamCancel = "kaiwu:cancel:t2v"

	CfgTaskExecuteType = "task_execute_type"
	CfgIdleWorkerNum   = "idle_worker_num"
)

const (
	StatusJobStop    = -1
	StatusJobPending = 1
	StatusJobRunning = 2
	StatusJobPaused  = 3
	StatusJobSucceed = 4
	StatusJobFailed  = 5
)
