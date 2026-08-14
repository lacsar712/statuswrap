package service

import "example.com/statuswrap/internal/status"

func LoadMissing(id string) error {
	return status.Wrap("load:"+id, status.ErrNotFound)
}
