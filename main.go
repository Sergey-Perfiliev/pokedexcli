package main

func main() {
	cfg := &config{commands: getCommands(), offset: 0}
	startRepl(cfg)
}
