## Go APRS-IS Client Implementation Guide

The entire process is a standard TCP socket connection, where you must follow the APRS-IS protocol for login and packet formatting.

### 1. Connection Details

You will use Go's built-in `net` package.

* **Server Address:** Use the round-robin DNS entry to spread the load.
* **Host:** `rotate.aprs2.net`


* **Recommended Port:** Use the user-defined filter port, which is standard for most clients.
* **Port:** `14580` (TCP)



### 2. The Go Connection

Use the `net.Dial` function to establish the TCP connection.

```go
package main

import (
    "bufio"
    "fmt"
    "net"
    "log"
)

func main() {
    server := "rotate.aprs2.net:14580"
    conn, err := net.Dial("tcp", server)
    if err != nil {
        log.Fatalf("Failed to connect to APRS-IS: %v", err)
    }
    defer conn.Close()
    
    // ... continue to Step 3: Login ...
}

```

### 3. The Login Sequence (Sending Data)

Immediately after connecting, you must send the **login line**. If you do not send this line, the server will disconnect you.

* **Format:** `user CALLSIGN-SSID pass PASSCODE vers SOFTWARENAME VERSION [filter FILTER_EXPRESSION]`
* **Required Fields:** `user`, `CALLSIGN-SSID`, `pass`, `vers`, `SOFTWARENAME`, `VERSION`.
* **Passcode:**
* For **receive-only** (if you don't send anything), use `pass -1`.
* For **send/receive** (I-Gate or general client), you **must** use a valid, calculated passcode for your callsign. (This is generally not shared publicly and must be obtained from the APRS-IS documentation or an APRS utility.)


* **Filter (Optional but Recommended):** Use a filter expression (e.g., `filter r/33/-96/25` for a 25km radius around a lat/long) to minimize the data you receive and reduce server load.

**Example Login (Send-Only Passcode):**

```go
    // Replace these with your actual details
    callsign := "N0CALL-12"
    passcode := "-1" // -1 for receive-only, or your actual calculated passcode
    appName := "GoAPRS"
    appVersion := "1.0"
    filter := "filter r/40/-105/50" // Example: 50km radius around lat 40, lon -105

    loginLine := fmt.Sprintf("user %s pass %s vers %s %s %s\r\n", callsign, passcode, appName, appVersion, filter)
    
    // Write the login line to the connection
    _, err = conn.Write([]byte(loginLine))
    if err != nil {
        log.Fatalf("Failed to send login line: %v", err)
    }
    log.Printf("Sent login: %s", loginLine)

```

### 4. Receiving Data (The Core Loop)

The server will immediately start streaming APRS packets (or status messages starting with `#`) line by line. You must use a buffered reader (`bufio.Reader`) to handle this stream.

```go
    reader := bufio.NewReader(conn)

    // Receive the initial server banner and then start the main loop
    for {
        // ReadString('\n') will read until a newline, which separates each packet/message
        line, err := reader.ReadString('\n')
        if err != nil {
            // Handle connection close or error
            log.Printf("Connection closed or error: %v", err)
            return
        }
        
        // Trim leading/trailing whitespace and the mandatory CR/LF
        packet := strings.TrimSpace(line)

        if len(packet) > 0 {
            if strings.HasPrefix(packet, "#") {
                // This is a server status or comment line
                fmt.Printf("[SERVER MESSAGE]: %s\n", packet)
            } else {
                // This is an actual APRS packet
                fmt.Printf("[APRS PACKET]: %s\n", packet)
                // TODO: Your packet parsing logic goes here
            }
        }
    }

```

### 5. Sending APRS Packets

To send data (e.g., a position report), you must also format it in the standard **TNC2 format** and send it followed by a **carriage return and line feed (`\r\n`)**.

**Example APRS Packet Format:**

`MYCALL-SSID>PATH:CONTROL_FIELD:DATA\r\n`

```go
    // Example: A simple position report
    aprsPacket := "N0CALL-12>APRS,T2HUB:!3403.20N/09647.90W$My Go Application Test\r\n"
    
    // Send the packet
    _, err = conn.Write([]byte(aprsPacket))
    if err != nil {
        log.Printf("Failed to send APRS packet: %v", err)
    } else {
        log.Printf("Sent APRS packet: %s", strings.TrimSpace(aprsPacket))
    }

```

### Next Steps for Your Project:

1. **Passcode Generation:** Since you want to **send** data, you need the algorithm to generate the valid APRS-IS passcode for your callsign. You must contact an APRS server operator or find an open-source utility that implements the algorithm.
2. **Packet Parsing:** The critical next step is writing a Go struct and a parser to turn the raw TNC2 format strings (e.g., `N0CALL-12>APRS,TCPIP*:!3403.20N/09647.90W$...`) into usable Go objects.

Would you like me to find some open-source Go libraries that might already handle the connection, login, and packet parsing for you?