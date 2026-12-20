// Package protocol implements parsing and formatting of RFC 42TAP lines.
package protocol

const MaxLineLen = 1024

const (
	CmdConnect      = "CONNECT"
	CmdLook         = "LOOK"
	CmdMove         = "MOVE"
	CmdQuit         = "QUIT"
	CmdChat         = "CHAT"
	CmdWho          = "WHO"
	CmdGroup        = "GROUP"
	CmdTake         = "TAKE"
	CmdDrop         = "DROP"
	CmdUse          = "USE"
	CmdInventory    = "INVENTORY"
	CmdTalk         = "TALK"
	CmdAttack       = "ATTACK"
	CmdStatus       = "STATUS"
	CmdQuest        = "QUEST"
	CmdQuests       = "QUESTS"
	CmdAbandonQuest = "ABANDON_QUEST"
)

// CHAT scopes and events categories
const (
	ScopeGlobal = "GLOBAL"
	ScopeRoom   = "ROOM"
	ScopeGroup  = "GROUP"
	ScopeStats  = "STATS"
	ScopePlayer = "PLAYER"
)

// PRESENCE actions
const (
	PresenceEvent = "PRESENCE"
	PresenceEnter = "ENTER"
	PresenceLeave = "LEAVE"
)

// GROUP sub-commands
const (
	GroupCreate = "CREATE"
	GroupInvite = "INVITE"
	GroupJoin   = "JOIN"
	GroupLeave  = "LEAVE"
)

const (
	MsgConnected = "connected"
	MsgBye       = "bye"
)

const (
	FieldRoom      = "room"
	FieldPlayers   = "players"
	FieldTaken     = "taken"
	FieldDropped   = "dropped"
	FieldItems     = "item"
	FieldHealthy   = "healthy"
	FieldCombat    = "combat"
	FieldEmpty     = ""
	FieldVictory   = "victory"
	FieldDefeated  = "defeated"
	FieldActive    = "active"
	FieldCompleted = "completed"
	FieldGroup     = "group"
)

const (
	EvtCombat   = "COMBAT"
	EvtResult   = "RESULT"
	EvtDefeated = "DEFEATED"
	EvtRespawn  = "RESPAWN"
)

const QuestCompleted = "COMPLETED"

// Kind is the type of a line sent by the server.
// Its value is the keyword that starts the line.
type Kind string

// Kinds of server lines. KindUnknown is the zero value
// of Kind; ParseLine never returns it.
const (
	KindUnknown Kind = ""
	KindOK      Kind = "OK"
	KindErr     Kind = "ERR"
	KindEvent   Kind = "EVT"
)

// TypeChat is the type of a chat event.
const TypeChat = "CHAT"

const NewLeader = "NEW_LEADER"

// ErrorCode struct contains the code and the associated error message
type ErrorCode struct {
	Code    int
	Message string
}

var (
	ErrNameInUse           = ErrorCode{201, "NAME_IN_USE"}
	ErrNoExit              = ErrorCode{301, "NO_EXIT"}
	ErrBadRequest          = ErrorCode{400, "BAD_REQUEST"}
	ErrNotInGroup          = ErrorCode{401, "NOT_IN_GROUP"}
	ErrAlreadyInGroup      = ErrorCode{402, "ALREADY_IN_GROUP"}
	ErrNotAuthenticated    = ErrorCode{403, "NOT_AUTHENTICATED"}
	ErrItemNotFound        = ErrorCode{404, "ITEM_NOT_FOUND"}
	ErrItemNotObtainable   = ErrorCode{404, "ITEM_NOT_OBTAINABLE"}
	ErrItemNotConsumable   = ErrorCode{404, "ITEM_NOT_CONSUMABLE"}
	ErrItemNotInInventory  = ErrorCode{404, "ITEM_NOT_IN_INVENTORY"}
	ErrNPCNotFound         = ErrorCode{404, "NPC_NOT_FOUND"}
	ErrNPCNotHostile       = ErrorCode{405, "NPC_NOT_HOSTILE"}
	ErrNoQuestAvailable    = ErrorCode{406, "NO_QUEST_AVAILABLE"}
	ErrMaxItemsInInventory = ErrorCode{407, "MAX_ITEMS_IN_INVENTORY"}
	ErrOnlyGroupMember     = ErrorCode{408, "ONLY_GROUP_MEMBER"}
	ErrAlreadyInPending    = ErrorCode{409, "ALREADY_IN_PENDING"}
	ErrConnectionFailed    = ErrorCode{900, "CONNECTION_FAILED"}
	ErrSendFailed          = ErrorCode{901, "SEND_FAILED"}
)
