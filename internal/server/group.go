package server

import (
	"fmt"
	"os"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func removePlayer(entity []*Player, target *Player) []*Player {

	result := []*Player{}

	for _, item := range entity {
		if item.name != target.name {
			result = append(result, item)
		}
	}

	return result
}

func eventLeave(player *Player, target string) {

	response, err := protocol.FormatEvent(protocol.ScopeGroup, protocol.PresenceLeave, target)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	if _, err := fmt.Fprint(player.conn, response); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func eventLeader(player *Player, newLeader string) {

	player.groupPlayer.id = newLeader
	player.groupPlayer.leader = newLeader

	response, err := protocol.FormatEvent(protocol.ScopeGroup, protocol.NewLeader, newLeader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	if _, err := fmt.Fprint(player.conn, response); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func eventInvite(player *Player, guest *Player) {

	response, err := protocol.FormatEvent(protocol.ScopeGroup, protocol.GroupInvite, player.groupPlayer.leader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	if _, err := fmt.Fprint(guest.conn, response); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func eventJoin(player *Player) {

	response, err := protocol.FormatEvent(protocol.ScopeGroup, protocol.GroupJoin, player.name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	for _, p := range player.groupPlayer.members {
		if player.name != p.name {
			if _, err := fmt.Fprint(p.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
}

func groupCreate(player *Player) string {

	if !player.inGroup {
		group := &GroupPlayer{
			id:            player.name,
			leader:        player.name,
			members:       []*Player{player},
			pendingInvite: []*Player{},
		}
		player.groupPlayer = group
		player.inGroup = true
		s := fmt.Sprintf("%s=%s.%s", protocol.FieldGroup, protocol.FieldGroup, group.id)
		response, err := protocol.FormatOK(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return protocol.FormatErr(protocol.ErrSendFailed)
		}
		return response
	}

	return protocol.FormatErr(protocol.ErrAlreadyInGroup)
}

func groupLeave(player *Player) string {

	if !player.inGroup {
		return protocol.FormatErr(protocol.ErrNotInGroup)
	}

	emptyGroup := &GroupPlayer{
		id:            protocol.FieldEmpty,
		leader:        protocol.FieldEmpty,
		members:       []*Player{},
		pendingInvite: []*Player{},
	}

	if len(player.groupPlayer.members) <= 1 {
		player.groupPlayer = emptyGroup
		player.inGroup = false
		return string(protocol.KindOK) + "\n"
	}

	if player.groupPlayer.leader == player.name {
		var newLeader *Player
		newGroupMembers := removePlayer(player.groupPlayer.members, player)
		newLeader = newGroupMembers[0]
		for _, p := range newGroupMembers {
			p.groupPlayer.members = newGroupMembers
			eventLeave(p, player.name)
			eventLeader(p, newLeader.name)
		}
		player.groupPlayer = emptyGroup
		player.inGroup = false
	} else {
		newGroupMembers := removePlayer(player.groupPlayer.members, player)
		for _, p := range newGroupMembers {
			p.groupPlayer.members = newGroupMembers
			eventLeave(p, player.name)
		}
		player.groupPlayer = emptyGroup
		player.inGroup = false
	}

	return string(protocol.KindOK) + "\n"
}

func groupInvite(player *Player, registry *Registry, guest string) string {

	if !player.inGroup {
		return protocol.FormatErr(protocol.ErrNotInGroup)
	}

	guestPlayer := getSinglePlayer(registry, guest)
	if guestPlayer == nil {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	if guestPlayer.inGroup {
		return protocol.FormatErr(protocol.ErrAlreadyInGroup)
	}

	for _, p := range player.groupPlayer.pendingInvite {
		if p.name == guestPlayer.name {
			return protocol.FormatErr(protocol.ErrAlreadyInPending)
		}
	}

	player.groupPlayer.pendingInvite = append(player.groupPlayer.pendingInvite, guestPlayer)
	eventInvite(player, guestPlayer)

	return string(protocol.KindOK) + "\n"
}

func isInvited(group *GroupPlayer, player *Player) bool {

	if group == nil || player == nil {
		return false
	}

	for _, p := range group.pendingInvite {
		if p.name == player.name {
			return true
		}
	}

	return false
}

func groupJoin(player *Player, registry *Registry, target string) string {

	if player.inGroup {
		return protocol.FormatErr(protocol.ErrAlreadyInGroup)
	}

	targetPlayer := getSinglePlayer(registry, target)
	if targetPlayer == nil || !targetPlayer.inGroup {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	if targetPlayer.name != targetPlayer.groupPlayer.leader {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	if !isInvited(targetPlayer.groupPlayer, player) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	targetPlayer.groupPlayer.members = append(targetPlayer.groupPlayer.members, player)
	player.groupPlayer = targetPlayer.groupPlayer
	player.inGroup = true
	targetPlayer.groupPlayer.pendingInvite = removePlayer(targetPlayer.groupPlayer.pendingInvite, player)
	eventJoin(player)

	s := fmt.Sprintf("%s=%s.%s", protocol.FieldGroup, protocol.FieldGroup, player.groupPlayer.leader)
	response, err := protocol.FormatOK(s)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}

func group(player *Player, cmdArgs string, registry *Registry) string {

	if protocol.ParseNoArgs(cmdArgs) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	arg, username, err := protocol.ParseGroupArgs(cmdArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	registry.groupMu.Lock()
	defer registry.groupMu.Unlock()

	switch arg {
	case protocol.GroupCreate:
		response := groupCreate(player)
		return response
	case protocol.GroupInvite:
		response := groupInvite(player, registry, strings.ToLower(username))
		return response
	case protocol.GroupJoin:
		response := groupJoin(player, registry, strings.ToLower(username))
		return response
	case protocol.GroupLeave:
		response := groupLeave(player)
		return response
	}

	return protocol.FormatErr(protocol.ErrBadRequest)
}
