package tnc

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/cmgann/aprs-passcode/aprs"
	"github.com/cmgann/aprs-tnc-go/aprsis"
)

func Start(callsign string, filter string) {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// --- Configuration ---
	passcode := strconv.Itoa(aprs.Passcode(callsign))
	appInfo := "GoAPRSClient 1.0"
	// ---------------------

	client := aprsis.NewClient(callsign, passcode, appInfo, filter)

	if err := client.Connect(); err != nil {
		log.Fatalf("Fatal Connection Error: %v", err)
	}
	defer client.Close()

	log.Println("Connection established. Starting receive loop...")

	// In a real application, you would run sending and receiving in separate goroutines
	go func() {
		// Example of sending a packet 10 seconds after connection (requires real passcode)
		time.Sleep(10 * time.Second)
		// Position packet: MYCALL-SSID>APRS,T2HUB:!LatLon-Comment
		// packetToSend := fmt.Sprintf("%s>APRS,T2HUB:!3403.20N/09647.90W$Test from Go Package", callsign)
		// if err := client.SendPacket(packetToSend); err != nil {
		//     log.Printf("Send Error: %v", err)
		// }
	}()

	// Main receive loop
	for {
		packet, err := client.ReceivePacket()
		if err != nil {
			log.Printf("Receive Error (Connection Closed?): %v", err)
			break
		}

		if strings.HasPrefix(packet, "#") {
			// Server comments or announcements
			log.Printf("[SERVER] %s", packet)
		} else {
			// Actual APRS data packet
			log.Printf("[PACKET] %s", packet)
			// TODO: Parse the packet into a data structure here
		}
	}
}
