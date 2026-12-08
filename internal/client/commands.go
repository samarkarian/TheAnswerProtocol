package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// ErrUnexpectedServerResponse is returned when the server response is not what the command expected.
var ErrUnexpectedServerResponse = errors.New("client: unexpected server response")

// Connect sends the CONNECT command and handles the server response.
func (c *Client) Connect(ctx context.Context, name string) error {
	if err := protocol.ValidateUsername(name); err != nil {
		return err
	}

	if _, err := c.Send(ctx, protocol.CmdConnect, name); err != nil {
		return err
	}
	c.mu.Lock()
	c.name = strings.ToLower(name)
	c.mu.Unlock()
	return nil
}

// Look sends the LOOK command and handles the server response.
func (c *Client) Look(ctx context.Context) (protocol.LookResponse, error) {
	msg, err := c.Send(ctx, protocol.CmdLook, "")
	if err != nil {
		return protocol.LookResponse{}, err
	}

	lookResponse := protocol.LookResponse{}
	if err := json.Unmarshal([]byte(msg.Data), &lookResponse); err != nil {
		return protocol.LookResponse{}, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return lookResponse, nil
}

// Move sends MOVE and returns the ID of the new room.
func (c *Client) Move(ctx context.Context, dir direction.Direction) (roomID string, err error) {
	msg, err := c.Send(ctx, protocol.CmdMove, string(dir))
	if err != nil {
		return "", err
	}
	roomID, ok := protocol.ParseKV(msg.Data)["room"]
	if !ok || roomID == "" {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedServerResponse, msg.Data)
	}
	return roomID, nil
}

// Take sends TAKE and returns the ID of the taken item.
func (c *Client) Take(ctx context.Context, item string) (itemID string, err error) {
	if strings.TrimSpace(item) == "" {
		return "", protocol.ErrMalformedCommand
	}
	msg, err := c.Send(ctx, protocol.CmdTake, item)
	if err != nil {
		return "", err
	}
	itemID, ok := protocol.ParseKV(msg.Data)["taken"]
	if !ok || itemID == "" {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedServerResponse, msg.Data)
	}
	return itemID, nil
}

// Drop sends DROP and returns the ID of the dropped item.
func (c *Client) Drop(ctx context.Context, item string) (itemID string, err error) {
	if strings.TrimSpace(item) == "" {
		return "", protocol.ErrMalformedCommand
	}
	msg, err := c.Send(ctx, protocol.CmdDrop, item)
	if err != nil {
		return "", err
	}
	itemID, ok := protocol.ParseKV(msg.Data)["dropped"]
	if !ok || itemID == "" {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedServerResponse, msg.Data)
	}
	return itemID, nil
}

// Inventory sends INVENTORY and returns the list of the items in the client inventory.
func (c *Client) Inventory(ctx context.Context) ([]string, error) {
	msg, err := c.Send(ctx, protocol.CmdInventory, "")
	if err != nil {
		return nil, err
	}

	inventory := []string{}
	if err := json.Unmarshal([]byte(msg.Data), &inventory); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return inventory, nil
}

// Chat sends CHAT for the given scope.
func (c *Client) Chat(ctx context.Context, scope, message string) error {
	if strings.TrimSpace(message) == "" {
		return protocol.ErrMalformedCommand
	}
	scope = strings.ToUpper(scope)
	switch scope {
	case protocol.ScopeGlobal, protocol.ScopeGroup, protocol.ScopeRoom:
	default:
		return protocol.ErrMalformedCommand
	}
	_, err := c.Send(ctx, protocol.CmdChat, scope+" "+message)
	return err
}

// Who sends WHO and returns the number of players connected to the server.
// The response of the server must follow the RPC: key with players=<int>, not a JSON.
func (c *Client) Who(ctx context.Context) (players int, err error) {
	msg, err := c.Send(ctx, protocol.CmdWho, "")
	if err != nil {
		return 0, err
	}
	data := protocol.ParseKV(msg.Data)
	players, err = strconv.Atoi(data["players"])
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}
	return players, nil
}

// Talk sends TALK and returns the dialogue of the npc.
// The response of the server must follow the RPC: a string, not a JSON.
func (c *Client) Talk(ctx context.Context, npc string) (dialogue string, err error) {
	if strings.TrimSpace(npc) == "" {
		return "", protocol.ErrMalformedCommand
	}
	msg, err := c.Send(ctx, protocol.CmdTalk, npc)
	if err != nil {
		return "", err
	}
	return msg.Data, nil
}

// Attack sends ATTACK and returns the AttackResult on the npc.
func (c *Client) Attack(ctx context.Context, npc string) (protocol.AttackResult, error) {
	if strings.TrimSpace(npc) == "" {
		return protocol.AttackResult{}, protocol.ErrMalformedCommand
	}
	msg, err := c.Send(ctx, protocol.CmdAttack, npc)
	if err != nil {
		return protocol.AttackResult{}, err
	}

	attackResult := protocol.AttackResult{}
	if err := json.Unmarshal([]byte(msg.Data), &attackResult); err != nil {
		return protocol.AttackResult{}, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return attackResult, nil
}

// Status sends STATUS and returns the PlayerStatus of the client.
func (c *Client) Status(ctx context.Context) (protocol.PlayerStatus, error) {
	msg, err := c.Send(ctx, protocol.CmdStatus, "")
	if err != nil {
		return protocol.PlayerStatus{}, err
	}

	playerStatus := protocol.PlayerStatus{}
	if err := json.Unmarshal([]byte(msg.Data), &playerStatus); err != nil {
		return protocol.PlayerStatus{}, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return playerStatus, nil
}

// Quit sends QUIT and closes the connection.
func (c *Client) Quit(ctx context.Context) error {
	c.closing.Store(true)

	if _, err := c.Send(ctx, protocol.CmdQuit, ""); err != nil {
		c.closing.Store(false)
		return err
	}
	// close client
	_ = c.Close()
	<-c.Done()
	return nil
}

// Quest sends QUEST and returns the QuestOffer of the npc.
func (c *Client) Quest(ctx context.Context, npc string) (protocol.QuestOffer, error) {
	if strings.TrimSpace(npc) == "" {
		return protocol.QuestOffer{}, protocol.ErrMalformedCommand
	}

	msg, err := c.Send(ctx, protocol.CmdQuest, npc)
	if err != nil {
		return protocol.QuestOffer{}, err
	}

	questOfferResult := protocol.QuestOffer{}
	if err := json.Unmarshal([]byte(msg.Data), &questOfferResult); err != nil {
		return protocol.QuestOffer{}, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return questOfferResult, nil
}

// Quests sends QUESTS and returns the progress (QuestProgress) of the player active and completed quests.
func (c *Client) Quests(ctx context.Context) ([]protocol.QuestProgress, error) {
	msg, err := c.Send(ctx, protocol.CmdQuests, "")
	if err != nil {
		return nil, err
	}

	questProgressResult := []protocol.QuestProgress{}
	if err := json.Unmarshal([]byte(msg.Data), &questProgressResult); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return questProgressResult, nil
}

// GroupCreate sends GROUP CREATE and returns the Group ID of the created group.
func (c *Client) GroupCreate(ctx context.Context) (groupID string, err error) {
	msg, err := c.Send(ctx, protocol.CmdGroup, protocol.GroupCreate)
	if err != nil {
		return "", err
	}
	groupID, ok := protocol.ParseKV(msg.Data)["group"]
	if !ok || groupID == "" {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedServerResponse, msg.Data)
	}
	return groupID, nil
}

// GroupJoin sends GROUP JOIN and returns the Group ID of the joined group.
func (c *Client) GroupJoin(ctx context.Context, leader string) (groupID string, err error) {
	if err := protocol.ValidateUsername(leader); err != nil {
		return "", err
	}
	msg, err := c.Send(ctx, protocol.CmdGroup, protocol.GroupJoin+" "+leader)
	if err != nil {
		return "", err
	}
	groupID, ok := protocol.ParseKV(msg.Data)["group"]
	if !ok || groupID == "" {
		return "", fmt.Errorf("%w: %q", ErrUnexpectedServerResponse, msg.Data)
	}
	return groupID, nil
}

// GroupInvite sends GROUP INVITE command, invites the player name to the group.
func (c *Client) GroupInvite(ctx context.Context, name string) error {
	if err := protocol.ValidateUsername(name); err != nil {
		return err
	}
	_, err := c.Send(ctx, protocol.CmdGroup, protocol.GroupInvite+" "+name)
	return err
}

// GroupLeave sends GROUP LEAVE command.
func (c *Client) GroupLeave(ctx context.Context) error {
	_, err := c.Send(ctx, protocol.CmdGroup, protocol.GroupLeave)
	return err
}
