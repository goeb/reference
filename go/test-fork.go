/*
 * This illustrate how a go program can fork on Linux.
 * 
 * Execution:
 *   go run test-fork.go
 *   In parent: 18931 4 11
 *   In child: 0 5 10
 *   wpid= 18931 , err= <nil>
 *   
 * HOWEVER, from time to time, this program deadlocks. Possible reasons:
 * - only async-safe code should be executed between a fork and an execve
 *   (which we don't have here), and fmt.Println is probably not async-safe.
 * - go uses a multi threaded runtime, and the child only inherits one thread.
 *   This might be an issue.
 */
package main

import (
	"fmt"
	"syscall"
)

func main() {
    foo := 4
    bar := 10
    id, _, _ := syscall.Syscall(syscall.SYS_FORK, 0, 0, 0)
    if id == 0 {
        foo++
        fmt.Println("In child:", id, foo, bar)
    } else {
        bar++
        fmt.Println("In parent:", id, foo, bar)

		var status syscall.WaitStatus
		var rusage syscall.Rusage
		wpid, err := syscall.Wait4(int(id), &status, 0, &rusage)
		fmt.Println("wpid=", wpid, ", err=", err)
    }
}
