package api

const (
	ErrorCodeInternal                    = "INTERNAL_SERVICE_ERROR"
	ErrorCodeBadRequest                  = "BAD_REQUEST"
	ErrorCodeInvalidSnapshot             = "INVALID_SNAPSHOT"
	ErrorCodeSnapshotNotFound            = "SNAPSHOT_NOT_FOUND"
	ErrorCodeDeltaNotFound               = "DELTA_NOT_FOUND"
	ErrorCodeUserNotFound                = "USER_NOT_FOUND"
	ErrorCodeRunescapeNameAlreadyTracked = "RUNESCAPE_NAME_ALREADY_TRACKED"
	ErrorCodeHiscoreTimeout              = "OSRS_HISCORE_TIMEOUT"
	ErrorCodeUnauthorized                = "UNAUTHORIZED"
	ErrorCodeGroupNotFound               = "GROUP_NOT_FOUND"
	ErrorCodeInvalidGroup                = "INVALID_GROUP"
	ErrorCodeGroupAlreadyTracked         = "GROUP_ALREADY_TRACKED"
	ErrorCodeGroupGoalNotFound           = "GROUP_GOAL_NOT_FOUND"
	ErrorCodeInvalidGroupGoal            = "INVALID_GROUP_GOAL"
)
