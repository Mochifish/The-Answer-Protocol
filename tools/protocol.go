package protocol

const MAX_LINE_BYTES = 1024
const PORT = 4242
const INIT_GREETING = "OK hello proto=1"

const (
	ErrNameUsed           = "ERR 201 NAME_IN_USE"
	ErrNoExit             = "ERR 301 NO_EXIT"
	ErrNotInGroup         = "ERR 401 NOT_IN_GROUP"
	ErrNotInvited         = "ERR 415 NOT_INVITED"
	ErrInvalidName        = "ERR 409 INVALID_NAME"
	ErrNotLeader          = "ERR 410 NOT_GROUP_LEADER"
	ErrAlreadyInGroup     = "ERR 402 ALREADY_IN_GROUP"
	ErrPlayerNotFound     = "ERR 403 PLAYER_NOT_FOUND"
	ErrItemNotFound       = "ERR 404 ITEM_NOT_FOUND"
	ErrItemNotInvent      = "ERR 404 ITEM_NOT_IN_INVENTORY"
	ErrNpcNotFound        = "ERR 404 NPC_NOT_FOUND"
	ErrNpcNotHostile      = "ERR 405 NPC_NOT_HOSTILE"
	ErrAlreadyConnected   = "ERR 413 ALREADY_CONNECTED"
	ErrBadRequest         = "ERR 408 BAD_REQUEST"
	ErrNotInCombat        = "ERR 412 NOT_IN_COMBAT"
	ErrNoQuest            = "ERR 406 NO_QUEST_AVAILABLE"
	ErrLineTooLong        = "ERR 418 LINE_TOO_LONG"
	ErrUnknownCmd         = "ERR 407 UNKNOWN_COMMAND"
	ErrNotAuthentificated = "ERR 414 NOT_AUTHENTICATED"
	ErrItemNotUsable      = "ERR 416 ITEM_NOT_USABLE"
	ErrQuestCooldown      = "ERR 417 QUEST_COOLDOWN"
	ErrTooManyRequests    = "ERR 420 TOO_MANY_REQUESTS"
	ErrConnectionFailed   = "ERR 900 CONNECTION_FAILED"
	ErrSendFailed         = "ERR 901 SEND_FAILED"
)
