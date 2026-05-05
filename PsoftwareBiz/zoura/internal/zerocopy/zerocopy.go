package zerocopy

import (
	"fmt"
	"io"
	"syscall"
)

const (
	SO_ZEROCOPY           = 60
	MSG_ZEROCOPY          = 0x4000000
	SizeofSockExtendedErr = 32
)

type Conn interface {
	io.ReadWriter
	SyscallConn() (syscall.RawConn, error)
}

func CopyZeroCopy(dst, src Conn) (written int64, err error) {
	dstRawConn, err := dst.SyscallConn()
	if err != nil {
		return 0, fmt.Errorf("getting dst raw conn: %w", err)
	}

	var setsockoptErr error
	err = dstRawConn.Control(func(fd uintptr) {
		setsockoptErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, SO_ZEROCOPY, 1)
	})
	if err != nil {
		return 0, fmt.Errorf("controlling dst connection: %w", err)
	}
	if setsockoptErr != nil {
		return 0, fmt.Errorf("setting SO_ZEROCOPY: %w", setsockoptErr)
	}

	buf := make([]byte, 32*1024)
	msg := make([]byte, syscall.CmsgSpace(SizeofSockExtendedErr))

	for {
		nr, er := src.Read(buf)
		if nr > 0 {
			var sendErr error
			err = dstRawConn.Write(func(fd uintptr) (done bool) {
				_, sendErr = syscall.SendmsgN(int(fd), buf[:nr], nil, nil, MSG_ZEROCOPY)
				return true
			})
			if err != nil {
				return written, fmt.Errorf("write control: %w", err)
			}
			if sendErr != nil {
				return written, fmt.Errorf("sendmsg: %w", sendErr)
			}

			var recvErr error
			err = dstRawConn.Read(func(fd uintptr) (done bool) {
				_, _, _, _, recvErr = syscall.Recvmsg(int(fd), nil, msg, syscall.MSG_ERRQUEUE)
				if recvErr == syscall.EAGAIN {
					return false
				}
				return true
			})
			if err != nil {
				return written, fmt.Errorf("read control: %w", err)
			}
			if recvErr != nil {
				return written, fmt.Errorf("recvmsg: %w", recvErr)
			}

			written += int64(nr)
		}
		if er != nil {
			if er != io.EOF {
				err = er
			}
			break
		}
	}
	return written, err
}
