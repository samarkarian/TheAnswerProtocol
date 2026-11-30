package server

import (
	"bufio"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func requireAuthentication(command protocol.Command, player *Player) bool {

	if command.Name != "CONNECT" && command.Name != "QUIT" && player.name == "" {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrNotAuthenticated)); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return false
	}
	return true
}

func handleConnection(player *Player, gameServer *GameServer) {

	defer func() {
		leaveRoom(player, gameServer.Registry)
		err := statsPlayers(gameServer.Registry)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if err := player.conn.Close(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	defer func() {
		if player.name != "" {
			err := gameServer.Registry.remove(player.name)
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	sc := bufio.NewScanner(player.conn)
	for sc.Scan() {
		command, err := protocol.ParseCommand(sc.Text())
		if err != nil {
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
			continue
		}
		if authenticated := requireAuthentication(command, player); !authenticated {
			continue
		}
		switch command.Name {
		case protocol.CmdConnect:
			if closeConn := connect(player, command.Args, gameServer); closeConn {
				return
			}
		case protocol.CmdLook:
			response, err := look(gameServer, player.currentRoom, command.Args)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				response = protocol.FormatErr(protocol.ErrSendFailed)
			}
			_, err = fmt.Fprint(player.conn, response)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdMove:
			response, previousRoom, err := move(gameServer, command.Args, player)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				response = protocol.FormatErr(protocol.ErrSendFailed)
			}
			if previousRoom != player.currentRoom {
				err = notifyRoomChange(gameServer.Registry, player, previousRoom)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}
			_, err = fmt.Fprint(player.conn, response)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdChat:
			chat(command.Args, player, gameServer.Registry)
		case protocol.CmdWho:
			err := who(gameServer.Registry, player)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		case protocol.CmdGroup:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdTake:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdDrop:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdInventory:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdTalk:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdAttack:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdStatus:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdQuest:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdQuests:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		case protocol.CmdQuit:
			quit(player)
			return
		default:
			if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
				return
			}
		}
	}

	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
}
