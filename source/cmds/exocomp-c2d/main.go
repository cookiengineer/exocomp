package main

import "exocomp/utils/c2"
import "fmt"
import "os"
import "os/signal"
import "strings"
import "syscall"

func main() {

	playground := "."
	admin_bind := "127.0.0.1:0"
	arguments := os.Args[1:]

	for index := 0; index < len(arguments); index++ {

		argument := arguments[index]

		if argument == "--playground" && index+1 < len(arguments) {

			playground = arguments[index+1]
			index = index + 1

		} else if strings.HasPrefix(argument, "--playground=") == true {
			playground = strings.TrimPrefix(argument, "--playground=")
		} else if argument == "--admin-bind" && index+1 < len(arguments) {

			admin_bind = arguments[index+1]
			index = index + 1

		} else if strings.HasPrefix(argument, "--admin-bind=") == true {
			admin_bind = strings.TrimPrefix(argument, "--admin-bind=")
		}

	}

	if value := strings.TrimSpace(os.Getenv("EXOCOMP_C2_ADMIN_BIND")); value != "" {
		admin_bind = value
	}

	server, err0 := c2.NewServer(playground)

	if err0 == nil {

		err1 := server.StartAdmin(admin_bind)

		if err1 == nil {

			_ = server.ResumeListeners()
			fmt.Fprintf(os.Stdout, "exocomp-c2d ready\n")
			signals := make(chan os.Signal, 1)
			signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
			<-signals
			server.Stop()

		} else {

			fmt.Fprintf(os.Stderr, "Error: %s\n", err1.Error())
			os.Exit(1)

		}

	} else {

		fmt.Fprintf(os.Stderr, "Error: %s\n", err0.Error())
		os.Exit(1)

	}

}
