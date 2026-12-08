package main

import (
	"time"

	"github.com/gdamore/tcell/v3"
	// "github.com/gdamore/tcell/v3/color"
)

func main() {
	game := NewGame(WithGridSize(8))

	// init cells
	game.grid[0][0].markAsAlive()
	game.grid[0][1].markAsAlive()
	game.grid[0][2].markAsAlive()
	game.grid[0][3].markAsAlive()
	game.grid[1][3].markAsAlive()
	game.grid[2][3].markAsAlive()
	game.grid[3][3].markAsAlive()
	game.grid[3][2].markAsAlive()

	s, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}

	if err := s.Init(); err != nil {
		panic(err)
	}

	s.Clear()

	quit := func() {
		err := recover()
		s.Fini()

		if err != nil {
			panic(err)
		}
	}

	defer quit()

	ticker := time.NewTicker(1000 * time.Millisecond)
	defer ticker.Stop()
	// defStyle := tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset)

	for game.generation >= 0 {

		game.Draw(s)
		s.Show()

		select {
		case ev := <-s.EventQ():
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyCtrlC {
					return
				}

			}
		case <-ticker.C:
			game.Update()
			s.Clear()
		}

	}
}
