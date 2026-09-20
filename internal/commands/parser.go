package commands

import (
	"flag"
	"fmt"
	"os"
)

// Config holds the options selected on the command line.
type Config struct {
	Debug bool
	Log   bool
	Ports bool
}

// ParseFlags reads the command line into a Config.
func ParseFlags() *Config {
	config := &Config{}

	flag.BoolVar(&config.Debug, "debug", false, "Enable debug output (includes all log messages)")
	flag.BoolVar(&config.Log, "log", false, "Enable info logging (scan progress)")
	flag.BoolVar(&config.Ports, "ports", false, "Also scan each device for open TCP ports")
	flag.Usage = printUsage

	flag.Parse()

	return config
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: netboop [options]\n\n")
	fmt.Fprintf(os.Stderr, "Zero-config network device discovery tool. Needs no root.\n\n")
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  netboop           # List devices on the local network\n")
	fmt.Fprintf(os.Stderr, "  netboop --ports   # Also show each device's open ports\n")
	fmt.Fprintf(os.Stderr, "  netboop --log     # Show scan progress messages\n")
	fmt.Fprintf(os.Stderr, "  netboop --debug   # Show detailed debug output\n")
}
