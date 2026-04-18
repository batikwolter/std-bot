package message

// Capabilities describes transport feature support for routing decisions.
type Capabilities struct {
	SupportsReply        bool
	SupportsMentions     bool
	SupportsReactions    bool
	SupportsEditDelete   bool
	SupportsButtons      bool
	SupportsMediaUpload  bool
	SupportsMultiAccount bool
}
