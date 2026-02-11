package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/muesli/termenv"

	"github.com/trevato/inter-face/internal/protocol"
	"github.com/trevato/inter-face/internal/server"
	"github.com/trevato/inter-face/internal/ui"
)

func main() {
	config := server.DefaultConfig()

	// Allow port override via env.
	if port := os.Getenv("PORT"); port != "" {
		fmt.Sscanf(port, "%d", &config.Port)
	}
	if host := os.Getenv("HOST"); host != "" {
		config.Host = host
	}
	if keyPath := os.Getenv("HOST_KEY_PATH"); keyPath != "" {
		config.HostKeyPath = keyPath
	}

	manager := server.NewManager(config)

	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%d", config.Host, config.Port)),
		wish.WithHostKeyPath(config.HostKeyPath),
		wish.WithMiddleware(
			bubbletea.MiddlewareWithProgramHandler(func(sess ssh.Session) *tea.Program {
				username := sess.User()
				if username == "" {
					username = "sailor"
				}

				player, existingLobby := manager.RegisterPlayer(username)

				pty, _, _ := sess.Pty()

				dispatch := func(action protocol.PlayerAction) {
					// Run async — dispatch calls player.Send() which writes to
					// the tea.Program's message channel. If called synchronously
					// from within Update(), the event loop is blocked waiting for
					// Update to return, deadlocking the channel write.
					go func() {
						switch a := action.(type) {
						case protocol.CreateGameAction:
							code, err := manager.CreateLobby(player)
							if err != nil {
								player.Send(protocol.ErrorMsg{Err: err})
								return
							}
							player.Send(protocol.GameCreatedMsg{Code: code})

						case protocol.JoinGameAction:
							err := manager.JoinLobby(player, a.Code)
							if err != nil {
								player.Send(protocol.ErrorMsg{Err: err})
							}

						case protocol.QuickMatchAction:
							_, matched := manager.QuickMatch(player)
							if !matched {
								player.Send(protocol.GameCreatedMsg{Code: "QUICK"})
							}

						default:
							player.Dispatch(action)
						}
					}()
				}

				m := ui.NewModel(username, dispatch)
				m.SetSize(pty.Window.Width, pty.Window.Height)

				p := tea.NewProgram(m,
					tea.WithInput(sess),
					tea.WithOutput(sess),
					tea.WithAltScreen(),
				)

				player.SetProgram(p)

				// If reconnecting to an existing lobby, re-send state.
				if existingLobby != nil {
					existingLobby.ReconnectPlayer(player)
				}

				go func() {
					<-sess.Context().Done()
					manager.UnregisterPlayer(username)
				}()

				return p
			}, termenv.TrueColor),
		),
	)
	if err != nil {
		log.Fatal("Could not create server", "error", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	log.Info("Starting SSH server", "host", config.Host, "port", config.Port)
	go func() {
		if err := s.ListenAndServe(); err != nil {
			log.Fatal("Server error", "error", err)
		}
	}()

	<-done
	log.Info("Shutting down...")
	ctx := context.Background()
	if err := s.Shutdown(ctx); err != nil {
		log.Fatal("Shutdown error", "error", err)
	}
}
