package model

type ClassRoom struct {
	ID      string
	Name    string
	Addr    string
	Mask    string
	Gateway string
}

func (c ClassRoom) GetName() string {
	return c.Name
}
