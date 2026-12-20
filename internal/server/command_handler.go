package server

import (
	"bufio"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func requireAuthentication(command protocol.Command, player *Player) bool {

	if command.Name != protocol.CmdConnect && command.Name != protocol.CmdQuit && player.name == protocol.FieldEmpty {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrNotAuthenticated)); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return false
	}
	return true
}

func handleConnection(player *Player, gameServer *GameServer) {

	defer func() {
		dropItems(gameServer, player)
		leaveRoom(player, gameServer.Registry)
		if player.inGroup {
			gameServer.Registry.groupMu.Lock()
			groupLeave(player)
			gameServer.Registry.groupMu.Unlock()
		}
		if err := statsPlayers(gameServer.Registry); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if err := player.conn.Close(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()

	defer func() {
		if player.name != protocol.FieldEmpty {
			if err := gameServer.Registry.remove(player.name); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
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
			response, err := look(gameServer, command.Args, player)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				response = protocol.FormatErr(protocol.ErrSendFailed)
			}
			if _, err := fmt.Fprint(player.conn, response); err != nil {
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
				if err := notifyRoomChange(gameServer.Registry, player, previousRoom); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdChat:
			chat(command.Args, player, gameServer.Registry)
		case protocol.CmdWho:
			response := who(gameServer.Registry, command.Args)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdGroup:
			response := group(player, command.Args, gameServer.Registry)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdTake:
			response := take(gameServer, command.Args, player)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdDrop:
			response, congratsResponse := drop(gameServer, command.Args, player)
			if congratsResponse == protocol.FieldEmpty {
				if _, err := fmt.Fprint(player.conn, response); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
			} else {
				if _, err := fmt.Fprint(player.conn, response); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
				if _, err := fmt.Fprint(player.conn, congratsResponse); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
			}
		case protocol.CmdUse:
			response := use(command.Args, player, gameServer)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdInventory:
			response := inventoryPlayer(player)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdTalk:
			response := talk(gameServer, command.Args, player)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdAttack:
			response, event, deathEvents, questResponse := attack(gameServer, command.Args, player)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			if event != protocol.FieldEmpty {
				combatEvent(event, gameServer, player, true)
			}
			if deathEvents != protocol.FieldEmpty {
				combatEvent(deathEvents, gameServer, player, false)
			}
			if questResponse != protocol.FieldEmpty {
				if _, err := fmt.Fprint(player.conn, questResponse); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
			}
			if player.hp == 0 {
				respawnPlayer(gameServer, player)
			}
		case protocol.CmdStatus:
			response := status(player, gameServer)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdQuest:
			response := quest(gameServer, command.Args, player)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdQuests:
			response := quests(gameServer, player, command.Args)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
		case protocol.CmdAbandonQuest:
			response := abandonQuest(gameServer, player, command.Args)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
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
