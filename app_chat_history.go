package main

import (
	"errors"

	"logbook/internal/generalchat"
)

var errGeneralChatUnavailable = errors.New("general chat service is not ready")

// SearchGeneralChats lists the conversations whose title or messages contain
// the query.
func (a *App) SearchGeneralChats(query string) ([]generalchat.Conversation, error) {
	if a.generalchat == nil {
		return nil, errGeneralChatUnavailable
	}
	return a.generalchat.SearchConversations(query)
}

// RenameGeneralChat sets a conversation's title; an empty one restores the
// title taken from its first message.
func (a *App) RenameGeneralChat(id int64, title string) error {
	if a.generalchat == nil {
		return errGeneralChatUnavailable
	}
	return a.generalchat.RenameConversation(id, title)
}

// DeleteGeneralChat removes a conversation for good.
func (a *App) DeleteGeneralChat(id int64) error {
	if a.generalchat == nil {
		return errGeneralChatUnavailable
	}
	return a.generalchat.DeleteConversation(id)
}
