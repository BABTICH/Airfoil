// Command airfoil runs the Airfoil pipeline: ingest, normalize, embed, cluster,
// score, summarize, write, publish.
//
// This main is thin by design. All logic lives in internal/.
package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "airfoil:", err)
		// Keep the console open long enough to read the error when launched by
		// double-clicking airfoil.exe in Windows Explorer.
		if runtime.GOOS == "windows" && len(os.Args) <= 1 {
			if fi, statErr := os.Stdin.Stat(); statErr == nil && fi.Mode()&os.ModeCharDevice != 0 {
				fmt.Fprint(os.Stderr, "\nPress Enter to exit...")
				_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
			}
		}
		os.Exit(1)
	}
}
