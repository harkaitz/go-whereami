package main

import (
	"os"
	"fmt"
	"strings"
	"github.com/pborman/getopt/v2"
	"github.com/harkaitz/go-whereami"
)

const help string =
`Usage: whereami OPTIONS...

Prints the current geographical location.

  -l LOCATOR,...  Specify allowed location mechanisms.
  -s SECONDS      Set location cache validity time (default: 60).
  -c              Print "latitude,longitude".
  -e              Include extra information in output.

Location mechanisms: ipinfo

Copyright (c) 2025 - Harkaitz Agirre - All rights reserved.`

func main() {
	var err           error
	var monitor       whereami.Monitor
	var locationFile  string
	var locators    []whereami.Locator = []whereami.Locator {}
	var locatorName   string
	
	var extra         string
	var coordinates   string

	defer func() {
		if err != nil {
			fmt.Fprintf(os.Stderr, "whereami: error: %v\n", err.Error())
			os.Exit(1)
		}
	}()

	// Parse command line arguments.
	hFlag := getopt.BoolLong("help", 'h')
	lFlag := getopt.StringLong("locators", 'l', "ipinfo")
	sFlag := getopt.IntLong("seconds", 's', 60)
	cFlag := getopt.BoolLong("coordinates", 'c')
	eFlag := getopt.BoolLong("extra", 'e')
	getopt.Parse()
	if *hFlag {
		fmt.Println(help)
		return
	}
	if *cFlag == false { // By default print all.
		*cFlag = true
		*eFlag = true
	}

	// Split mflag with commas.
	for _, locatorName = range strings.Split(*lFlag, ",") {
		switch strings.ToLower(strings.TrimSpace(locatorName)) {
		case "ipinfo":
			locators = append(locators, &whereami.IPInfo{})
		default:
			err = fmt.Errorf("unknown locator: %s", locatorName)
			return
		}
	}

	// Instanciate monitor.
	monitor, err = whereami.NewMonitor(
		locators,
		"",
		true,
	)
	if err != nil { return }

	// Load location.
	locationFile, _ = monitor.GetLocationFile()
	if locationFile != "" {
		err = monitor.LoadLocation(locationFile)
		if err != nil { return }
	}
	
	// Print coordinates.
	if *cFlag {
		coordinates, extra, err = monitor.GetCoordinates(*sFlag)
		if err != nil { return }
		PrintLn(coordinates, extra, *eFlag)
	}

	// Save location.
	if locationFile != "" {
		err = monitor.SaveLocation(locationFile)
		if err != nil { return }
	}

	return
}

func PrintLn(s, e string, includeExtra bool) {
	if includeExtra && e != "" {
		fmt.Printf("%s (%s)\n", s, e)
	} else {
		fmt.Println(s)
	}
}
