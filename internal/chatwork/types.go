package chatwork

// Room is a minimal subset of Chatwork room data we store.
type Room struct {
	RoomID   int    `json:"room_id"`
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Role     string `json:"role,omitempty"`
	Sticky   int    `json:"sticky,omitempty"`
	Unread   int    `json:"unread_num,omitempty"`
	Mention  int    `json:"mention_num,omitempty"`
	MyTask   int    `json:"mytask_num,omitempty"`
	Message  int    `json:"message_num,omitempty"`
	File     int    `json:"file_num,omitempty"`
	Task     int    `json:"task_num,omitempty"`
	IconPath string `json:"icon_path,omitempty"`
	LastURL  string `json:"last_update_time,omitempty"`
}

// Account is a minimal subset of Chatwork account data embedded in a message.
type Account struct {
	AccountID int    `json:"account_id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_image_url,omitempty"`
}

// Message is a minimal subset of Chatwork message data we store.
type Message struct {
	MessageID  string  `json:"message_id"`
	Account    Account `json:"account"`
	Body       string  `json:"body"`
	SendTime   int64   `json:"send_time"`
	UpdateTime int64   `json:"update_time"`
}
