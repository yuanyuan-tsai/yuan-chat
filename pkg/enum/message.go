package enum

const (
	MessageStatusUnsent = iota
	MessageStatusSent
)

const (
	MessageTypeText = iota
	MessageTypeVoice
	MessageTypeFile
	MessageTypeAudioOrVideoCall
)
