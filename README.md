# `go-aprsis-client`

## 📡 Automatic Packet Reporting System Internet Service (APRS-IS) Client

This is a **pure Go** package designed to connect to the APRS-IS network via TCP/IP. It allows for full bidirectional communication—streaming live APRS data and injecting new packets (positions, messages, etc.) into the network.

The package is built with a focus on type safety and idiomatic Go, especially with its fluent filter builder API.

## 🚀 Features

* **Bidirectional Communication:** Send and receive APRS packets over TCP.
* **Fluent Filter Builder:** Easily construct complex AND/OR filter strings using method chaining (e.g., `.FromCallsign("...").And().OfType("p")`).
* **Type Safety:** Uses structured types for Callsign, Passcode, and Filters to enforce protocol compliance.
* **Concurrent Ready:** Designed to be used efficiently within Go routines for background streaming.

## 📦 Installation

To use this package in your project, run:

```bash
go get your-module-path/aprsis

```

*(Note: Replace `your-module-path` with the actual path defined in your `go.mod` file.)*

## 💡 Quick Start: Receiving Data

The core steps involve creating a client, connecting, and starting a loop to receive packets.

```go
package main

import (
	"fmt"
	"log"
	"strings"
	"your-module-path/aprsis" // Adjust import path
)

func main() {
    // 1. Configure Client (use Passcode "-1" for receive-only)
    // Create a complex filter: (Source is KJ5EHH OR Destination is W5XJ) AND (Must be a Position Report)
    filter := aprsis.NewFilter().
        FromCallsign("KJ5EHH").
        Or().
        ToCallsign("W5XJ").
        And().
        OfType("p").
        Build()
        
    client, err := aprsis.NewClient(
        "N0CALL-0", // Your Callsign-SSID
        "-1",       // Passcode (Use actual calculated code for Transmit)
        "GoAPRSClient 1.0",
        filter,
    )
    if err != nil {
        log.Fatalf("Configuration error: %v", err)
    }

    // 2. Connect and defer close
    if err := client.Connect(); err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer client.Close()

    log.Printf("Connected successfully. Filter: %s", filter)

    // 3. Start receiving loop
    for {
        packet, err := client.ReceivePacket()
        if err != nil {
            log.Printf("Connection closed: %v", err)
            break
        }
        
        if strings.HasPrefix(packet, "#") {
            fmt.Printf("[SERVER] %s\n", packet)
        } else {
            fmt.Printf("[APRS] %s\n", packet)
        }
    }
}

```

## 🏗️ Filter Builder API

The `aprsis.NewFilter()` function provides a clean, declarative way to generate the complex APRS-IS filter string.

| Method | Syntax | APRS-IS Equivalent | Logic |
| --- | --- | --- | --- |
| **`.FromCallsign(c)`** | `b/CALLSIGN` | `b/c` | Selects packets **from** a source callsign. |
| **`.ToCallsign(c)`** | `d/CALLSIGN` | `d/c` | Selects packets **addressed to** a destination callsign. |
| **`.InRadius(lat, lon, dist)`** | `r/lat/lon/dist` | `r/...` | Selects packets within a radius (km). |
| **`.OfType(t)`** | `t/TYPECODES` | `t/...` | Selects packets matching specific types (e.g., `p` for position, `m` for weather). |
| **`.And()`** | Separator: **`;`** | **AND** | Requires the next clause to be true. |
| **`.Or()`** | Separator: **`,`** | **OR** | Requires either the preceding group OR the next clause to be true. |

### Example: AND/OR Logic

```go
// Goal: (Weather data AND within 100km of Dallas) OR (Any packet from WXSTN-1)
filter := aprsis.NewFilter().
    OfType("m"). // Weather Data (Group 1 start)
    And().
    InRadius(32.77, -96.79, 100). // ... AND 100km radius (Group 1 end)
    Or().
    FromCallsign("WXSTN-1"). // ... OR from WXSTN-1 (Group 2)
    Build()
    
// Result: " filter t/m;r/32.7700/-96.7900/100,b/WXSTN-1"

```

## 📝 APRS Packet Injection (Sending Data)

To send data, you must have a valid APRS-IS Passcode (not `-1`) configured on your client.

```go
// Ensure client is connected with a valid Passcode first
// This example sends a position report in TNC2 format:
packet := "N0CALL-12>APRS,T2HUB:!3403.20N/09647.90W$Go Client Test"

if err := client.SendPacket(packet); err != nil {
    log.Printf("Failed to send packet: %v", err)
} else {
    log.Println("Packet sent successfully.")
}

```

## 🧪 Testing

All tests can be run recursively from the root of your module:

```bash
go test ./...

```

To check code coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

```