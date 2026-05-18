package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter your email address: ")

	fmt.Printf("domain, hasMax, hasPF, sprRecord, hasDMARC, dmracRecord\n")
	for scanner.Scan() {
		checkDomain(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Could not read from input : %\n", err)
	}
}

func checkDomain(email string) {
	var hasMax, hasPF, hasDMARC bool
	var sprRecord, dmarcRecord string

	mxRecords, err := net.LookupMX(email)

	if err != nil {
		log.Printf("Error looking up MX records for %s: %v\n", email, err)
		return
	}

	if len(mxRecords) > 0 {
		hasMax = true
	}

	txtRecords, err := net.LookupTXT(email)

	if err != nil {
		log.Printf("Error looking up TXT records for %s: %v\n", email, err)
		return
	}

	// for _, record := range txtRecords {
	// 	if record == "v=spf1" {
	// 		hasPF = true
	// 		sprRecord = record
	// 	}
	// 	if record == "v=DMARC1" {
	// 		hasDMARC = true
	// 		dmarcRecord = record
	// 	}
	// }

	for _, record := range txtRecords {
		if strings.HasPrefix(record, "v=spf1") {
			hasPF = true
			sprRecord = record
			break
		}
	}

	dmarcRecords, err := net.LookupTXT("_dmarc." + email)
	if err != nil {
		log.Printf("Error looking up DMARC records for %s: %v\n", email, err)
	}

	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			hasDMARC = true
			dmarcRecord = record
			break
		}
	}

	fmt.Printf("%s, %t, %t, %s, %t, %s\n", email, hasMax, hasPF, sprRecord, hasDMARC, dmarcRecord)
}
