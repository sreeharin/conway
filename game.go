package main

import (
	"fmt"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type point struct {
	x, y int
}

type Game struct {
	gridSize   int
	generation int
	grid       [][]cell
}

// updateCell determines the fate of the cell at point x, y
// it interacts with its eight neighbours to figure out what will happen to the cell
func (g *Game) updateCell(p point) {
	//(x-1, y-1) (x-1, y) (x-1, y+1)
	//(x, y-1)   (x, y)   (x, y+1)
	//(x+1, y-1) (x+1, y) (x+1, y+1)
	directions := []point{
		point{-1, -1},
		point{-1, 0},
		point{-1, 1},
		point{0, -1},
		point{0, 1},
		point{1, -1},
		point{1, 0},
		point{1, 1},
	}

	/*
		Any live cell with fewer than two live neighbours dies, as if by underpopulation.
		Any live cell with two or three live neighbours lives on to the next generation.
		Any live cell with more than three live neighbours dies, as if by overpopulation.
		Any dead cell with exactly three live neighbours becomes a live cell, as if by reproduction.[3][4]: 3
	*/

	liveNeighbours := 0
	for _, dir := range directions {
		nX, nY := p.x+dir.x, p.y+dir.y
		if nX >= 0 && nX < g.gridSize && nY >= 0 && nY <= g.gridSize {
			if g.grid[nX][nY].isAlive() {
				liveNeighbours++
			}
		}
	}

	currentCell := g.grid[p.x][p.y]
	if currentCell.isAlive() {
		// any living cell with fewer than 2 or more than 3 live neighbour dies
		if liveNeighbours < 2 || liveNeighbours > 3 {
			g.grid[p.x][p.y].markAsDead()
		}
	} else {
		// any dead cell with exactly 3 live neighbours becomes alive through reproduction
		if liveNeighbours == 3 {
			g.grid[p.x][p.y].markAsAlive()
		}
	}
}

func (g *Game) Draw(s tcell.Screen) {
	style := tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset)
	// xmax, _ := s.Size()
	s.PutStrStyled(0, 0, "Conway's Game of Life", style)
	s.PutStrStyled(0, 1, fmt.Sprintf("Generation: %d", g.generation), style)
	for x := range g.gridSize {
		for y := range g.gridSize {
			cellChar := "."
			if g.grid[x][y].isAlive() {
				cellChar = fmt.Sprintf("x")
			}

			s.Put(x, y+3, cellChar, style)
		}
	}

}

func (g *Game) Update() {
	g.generation--
	for x := range g.gridSize - 1 {
		for y := range g.gridSize - 1 {
			p := point{x, y}
			g.updateCell(p)
		}
	}
}

type option func(*Game)

func WithGridSize(gridSize int) option {
	return func(g *Game) {
		g.gridSize = gridSize
	}
}

func WithGeneration(generation int) option {
	return func(g *Game) {
		g.generation = generation
	}
}

func NewGame(opts ...option) *Game {
	gridSize := 10
	generation := 20

	game := &Game{
		gridSize:   gridSize,
		generation: generation,
	}

	for _, opt := range opts {
		opt(game)
	}

	game.grid = make([][]cell, game.gridSize)
	for row := range game.gridSize {
		game.grid[row] = make([]cell, game.gridSize)
	}

	return game
}
