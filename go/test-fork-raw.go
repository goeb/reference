//go:build linux && (amd64 || 386)

// This program forks and avoids deadlocks in the child.

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	childMsgStart = []byte("child:  got control, doing some work\n")
	childMsgDone  = []byte("child:  work finished\n")
	childSteps    = [][]byte{
		[]byte("child:  step 1\n"),
		[]byte("child:  step 2\n"),
		[]byte("child:  step 3\n"),
	}
)

const sleepNanos = 300_000_000

func rawWrite(fd uintptr, b []byte) {
	syscall.RawSyscall(syscall.SYS_WRITE, fd,
		uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
}

func rawSleep() {
	ts := syscall.Timespec{Nsec: sleepNanos}
	syscall.RawSyscall(syscall.SYS_NANOSLEEP, uintptr(unsafe.Pointer(&ts)), 0, 0)
}

func child() {
	rawWrite(1, childMsgStart)
	for _, msg := range childSteps {
		rawSleep()
		rawWrite(1, msg)
	}
	rawWrite(1, childMsgDone)
	syscall.RawSyscall(syscall.SYS_EXIT_GROUP, 0, 0, 0)
}

func parent(childPID int) {
	fmt.Printf("parent: pid=%d forked child pid=%d\n", os.Getpid(), childPID)
	fmt.Println("parent: now waiting for child")

	var ws syscall.WaitStatus
	if _, err := syscall.Wait4(childPID, &ws, 0, nil); err != nil {
		fmt.Fprintf(os.Stderr, "wait4: %v\n", err)
		os.Exit(1)
	}

	switch {
	case ws.Exited():
		fmt.Printf("parent: child exited with status %d\n", ws.ExitStatus())
	case ws.Signaled():
		fmt.Printf("parent: child killed by signal %s\n", ws.Signal())
	}
}

func main() {
	pid, _, errno := syscall.RawSyscall(syscall.SYS_FORK, 0, 0, 0)
	if errno != 0 {
		fmt.Fprintf(os.Stderr, "fork: %v\n", errno)
		os.Exit(1)
	}
	if pid == 0 {
		child()
	}
	parent(int(pid))
}
