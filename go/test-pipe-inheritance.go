// This program illustrates how a parent process in go
// can send data to a child process in bash via 2 pipes.
//
// Execution:
// go run test-pipe-inheritance.go
// Creating r, w
// fd= 3
// Creating r2, w2
// fd2= 8
// parent: send: hello1
// parent: send: hello2
// parent: send: pipe1
// parent: send: pipe2
// parent: send: from go1
// parent: send: from go2
// child: starting: /dev/fd/3 /dev/fd/4
// child: recv from /dev/fd/3: hello1
// child: recv from /dev/fd/3: pipe1
// child: recv from /dev/fd/3: from go1
// child: recv from /dev/fd/4: hello2
// child: recv from /dev/fd/4: pipe2
// child: recv from /dev/fd/4: from go2
// child: completed
//
// Notes:
// "fd2= 8" is not passed to the child with this value. Go moves it to 4.
// As stated in https://pkg.go.dev/os/exec about ExtraFiles:
// > If non-nil, entry i becomes file descriptor 3+i.
// So...
//    cmd.ExtraFiles = []*os.File{r, r2}
// ... has the file descriptors 3 and 8 moved to 3 and 4.

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("Creating r, w")
	// Equivalent of pipe(): r = read end, w = write end.
	r, w, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	fd := r.Fd() // This is fd 3
	fmt.Println("fd=", fd)

	// Create a second pipe.
	fmt.Println("Creating r2, w2")
	r2, w2, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	fd2 := r2.Fd()
	fmt.Println("fd2=", fd2) // This is fd 8, but is is changed in the child, see cmd.ExtraFiles below.

	// Child reads requests from the file descriptors given as command line arguments
	script := `
echo child: starting: $*
for file in $*; do
	while IFS= read -r line; do
		echo "child: recv from $file: $line"
	done < $file
done
echo child: completed
`

	cmd := exec.Command("bash", "-c", script, "", "/dev/fd/3", "/dev/fd/4")
	// Entry i becomes file descriptor 3+i: ExtraFiles[0] -> fd 3, ExtraFiles[0] -> fd 4
	cmd.ExtraFiles = []*os.File{r, r2}
	// Have child's stdout and stderr redirected 
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}

	// The parent no longer needs the read ends.
	r.Close()
	r2.Close()

	for _, msg := range []string{"hello", "pipe", "from go"} {
		fmt.Println("parent: send:", msg+"1")
		if _, err := fmt.Fprintln(w, msg+"1"); err != nil {
			log.Fatal(err)
		}
		fmt.Println("parent: send:", msg+"2")
		if _, err := fmt.Fprintln(w2, msg+"2"); err != nil {
			log.Fatal(err)
		}
	}

	// Close our write ends so the child sees EOF and exits.
	w.Close()
	w2.Close()

	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
}
