package enum

const (
	ContactStatusNormal = iota
	ContactStatusBeBlack
	ContactStatusBlack
	ContactStatusBeDelete
	ContactStatusDelete
	ContactStatusSilence
	ContactStatusQuitGroup
	ContactStatusKickOutGroup
)

const (
	ContactTypeUser = iota
	ContactTypeGroup
)
