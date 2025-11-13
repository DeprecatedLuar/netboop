package commands

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Debug bool
	Log   bool
	All   bool
	Fast  bool
}

func ParseFlags() *Config {
	config := &Config{}

	flag.BoolVar(&config.Debug, "debug", false, "Enable debug output (includes all log messages)")
	flag.BoolVar(&config.Log, "log", false, "Enable info logging (scan progress)")
	flag.BoolVar(&config.All, "a", false, "Show all devices (including those with no hostname/vendor/ports)")
	flag.BoolVar(&config.Fast, "fast", false, "Skip TCP sweep, use only ARP scan (faster but may miss devices)")
	flag.Usage = printUsage

	flag.Parse()

	return config
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: netboop [options]\n\n")
	fmt.Fprintf(os.Stderr, "Zero-config network device discovery tool\n\n")
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nScan Methods:\n")
	fmt.Fprintf(os.Stderr, "  • With sudo/root: ARP scan + TCP sweep (comprehensive)\n")
	fmt.Fprintf(os.Stderr, "  • Without sudo:   TCP connect sweep only (~30-50 seconds)\n")
	fmt.Fprintf(os.Stderr, "  • With --fast:    ARP scan only (~2-3 seconds, requires sudo)\n")
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  netboop              # Run full scan\n")
	fmt.Fprintf(os.Stderr, "  netboop --log        # Show scan progress messages\n")
	fmt.Fprintf(os.Stderr, "  netboop --debug      # Show detailed debug output\n")
	fmt.Fprintf(os.Stderr, "  netboop -a           # Show all devices including hidden ones\n")
	fmt.Fprintf(os.Stderr, "  sudo netboop         # Use comprehensive scan (ARP + TCP)\n")
	fmt.Fprintf(os.Stderr, "  sudo netboop --fast  # Quick ARP-only scan\n")
}
