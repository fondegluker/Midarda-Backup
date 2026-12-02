package main

import (
"fmt"
"os"

"midarda-backup/internal/installer"
)

func main() {
// Parse installation mode
mode, err := installer.ParseMode(os.Args)
if err != nil {
fmt.Fprintf(os.Stderr, "Error: %v\n", err)
os.Exit(1)
}

// Create and run installer
inst := installer.NewInstaller(mode)
if err := inst.Run(); err != nil {
fmt.Fprintf(os.Stderr, "Installation failed: %v\n", err)
os.Exit(1)
}
}
