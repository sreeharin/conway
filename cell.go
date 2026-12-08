package main

type cell struct {
	alive bool
}

func (c *cell) isAlive() bool {
	return c.alive
}

func (c *cell) markAsDead() {
	c.alive = false
}

func (c *cell) markAsAlive() {
	c.alive = true
}
