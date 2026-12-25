package unixsocket

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"time"
)

const probeTimeout = 800 * time.Millisecond

var (
	ErrOccupied  = errors.New("the socket path is already occupied")
	ErrListening = errors.New("another process is already listening on the socket")
)

func RemoveStale(path string) error {
	before, err := ownedSocket(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	connection, err := net.DialTimeout("unix", path, probeTimeout)
	if err == nil {
		connection.Close()
		return ErrListening
	}
	if !refused(err) {
		return err
	}
	current, err := ownedSocket(path)
	if err != nil {
		return err
	}
	if !os.SameFile(before, current) {
		return ErrOccupied
	}
	return os.Remove(path)
}

func ownedSocket(path string) (fs.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSocket == 0 || !OwnedByUser(info) {
		return nil, ErrOccupied
	}
	return info, nil
}
