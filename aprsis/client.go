package aprsis

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

// Define the standard APRS-IS server details
const (
	DefaultServer = "rotate.aprs2.net:14580"
)

// Client represents a connection to the APRS-IS.
type Client struct {
	Callsign string
	Passcode string // Use -1 for Rx-only, or the calculated code for Tx/Rx
	AppInfo  string // e.g., "GoAPRS 1.0"
	Filter   string // APRS-IS filter string, e.g., "r/40/-105/50"

	conn   *net.TCPConn
	reader *bufio.Reader
}

// NewClient creates a new, uninitialized APRS-IS client.
// callsign must be in the format MYCALL-SSID (e.g., "N0CALL-12").
// passcode should be the calculated APRS-IS passcode or "-1" for Rx-only.
// appInfo is a string identifying your software (e.g., "MyClient 1.0").
func NewClient(callsign, passcode, appInfo string, filter string) *Client {
	return &Client{
		Callsign: callsign,
		Passcode: passcode,
		AppInfo:  appInfo,
		Filter:   filter,
	}
}

// Connect establishes the TCP connection and performs the APRS-IS login sequence.
func (c *Client) Connect() error {
	log.Printf("Attempting to connect to %s...", DefaultServer)

	// 1. Establish TCP Connection
	addr, err := net.ResolveTCPAddr("tcp", DefaultServer)
	if err != nil {
		return fmt.Errorf("failed to resolve address: %w", err)
	}
	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		return fmt.Errorf("failed to dial server: %w", err)
	}
	c.conn = conn
	c.reader = bufio.NewReader(conn)

	// 2. Send Login Line
	// user CALLSIGN-SSID pass PASSCODE vers SOFTWARENAME VERSION filter FILTER_EXPRESSION\r\n
	loginLine := fmt.Sprintf("user %s pass %s vers %s %s\r\n", c.Callsign, c.Passcode, c.AppInfo, c.Filter)

	_, err = c.conn.Write([]byte(loginLine))
	if err != nil {
		c.conn.Close()
		return fmt.Errorf("failed to send login line: %w", err)
	}

	log.Printf("Login successful. Waiting for data...")
	return nil
}

// Close disconnects the client from the APRS-IS server.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// SendPacket sends a single, properly formatted APRS TNC2 packet string to the network.
func (c *Client) SendPacket(packet string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to APRS-IS")
	}

	// APRS-IS requires a packet to be terminated by CR/LF
	data := packet + "\r\n"

	_, err := c.conn.Write([]byte(data))
	if err != nil {
		return fmt.Errorf("failed to send packet: %w", err)
	}
	log.Printf("Sent: %s", packet)
	return nil
}

// ReceivePacket reads one line from the APRS-IS stream.
// This function will block until a full line is received.
func (c *Client) ReceivePacket() (string, error) {
	if c.conn == nil {
		return "", fmt.Errorf("not connected to APRS-IS")
	}

	line, err := c.reader.ReadString('\n')
	if err != nil {
		return "", err // Includes EOF on disconnect
	}

	// Tidy up the line by removing the mandatory CR/LF
	return strings.TrimSpace(line), nil
}
