package meta

import "fmt"

const AppName = "todo-app"

var Version = "0.0.0+devel"
var GitSHA = "0000000000000000000000000000000000000000"

func CompleteAppName() string {
	return fmt.Sprintf("%s %s (%s)", AppName, Version, GitSHA)
}
