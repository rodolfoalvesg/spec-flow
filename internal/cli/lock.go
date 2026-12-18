package cli

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func lock() (func(), error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}

	dir = filepath.Join(dir, "flowspec")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(filepath.Join(dir, "run.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()

		return nil, errors.New("não foi possível obter o bloqueio de execução local")
	}

	return func() { f.Close() }, nil
}
